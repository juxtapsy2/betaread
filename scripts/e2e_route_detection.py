#!/usr/bin/env python3
"""End-to-end test of the Phase 1 route-detection flow against a running stack.

Covers: upload -> analysis -> color groups/holds -> image streaming ->
Beta generation -> confirmation -> corrections invalidating Beta -> listing.

Usage (with docker compose stack running):
    ai/.venv/bin/python scripts/e2e_route_detection.py
    API_BASE_URL=http://localhost:8080 ai/.venv/bin/python scripts/e2e_route_detection.py

Requires: httpx, numpy, opencv-python-headless (available in ai/.venv).
Exits non-zero on the first failed check.
"""

from __future__ import annotations

import os
import sys
import time
from pathlib import Path

import cv2
import httpx
import numpy as np

API_BASE_URL = os.environ.get("API_BASE_URL", "http://localhost:8080").rstrip("/")
POLL_TIMEOUT_SECONDS = float(os.environ.get("POLL_TIMEOUT_SECONDS", "90"))


def synthetic_wall_png(width: int = 480, height: int = 640) -> bytes:
    """Gray wall with three blue holds (bottom/mid/top) and two red holds."""
    image = np.full((height, width, 3), 128, dtype=np.uint8)
    blue = (210, 100, 50)  # BGR
    red = (47, 50, 220)  # BGR
    for center in [(120, 520), (160, 400), (200, 280)]:
        cv2.circle(image, center, 14, blue, thickness=-1)
    for center in [(340, 540), (360, 420)]:
        cv2.circle(image, center, 14, red, thickness=-1)
    ok, encoded = cv2.imencode(".png", image)
    if not ok:
        raise RuntimeError("failed to encode synthetic image")
    return encoded.tobytes()


def check(condition: bool, message: str) -> None:
    if not condition:
        print(f"FAIL: {message}")
        sys.exit(1)
    print(f"ok:   {message}")


def main() -> int:
    client = httpx.Client(base_url=API_BASE_URL, timeout=30.0)

    health = client.get("/api/v1/health/live")
    check(health.status_code == 200, f"backend live ({health.status_code})")

    # 1. Upload a wall image.
    image_bytes = synthetic_wall_png()
    upload_resp = client.post(
        "/api/v1/uploads",
        files={"image": ("wall.png", image_bytes, "image/png")},
    )
    check(upload_resp.status_code == 201, f"upload created ({upload_resp.status_code})")
    upload = upload_resp.json()
    upload_id = upload["id"]
    check(upload["content_type"] == "image/png", "content type is image/png")
    check(upload["byte_size"] == len(image_bytes), "byte size matches")

    # 2. Start analysis.
    analysis_resp = client.post("/api/v1/analyses", json={"upload_id": upload_id})
    check(analysis_resp.status_code == 201, f"analysis scheduled ({analysis_resp.status_code})")
    analysis_id = analysis_resp.json()["id"]
    check(analysis_resp.json()["status"] == "pending", "initial status pending")

    # 3. Poll until completed (or fail).
    deadline = time.monotonic() + POLL_TIMEOUT_SECONDS
    detail: dict = {}
    while time.monotonic() < deadline:
        poll = client.get(f"/api/v1/analyses/{analysis_id}")
        check(poll.status_code == 200, "analysis detail reachable")
        detail = poll.json()
        if detail["status"] in ("completed", "failed"):
            break
        time.sleep(1.0)
    check(detail.get("status") == "completed", f"analysis completed (got {detail.get('status')})")
    check(detail.get("width") == 480 and detail.get("height") == 640, "image dimensions stored")
    check(len(detail.get("color_groups", [])) >= 2, "at least two color groups detected")
    check(len(detail.get("holds", [])) >= 5, "at least five holds detected")
    check(detail.get("beta") is None, "no beta yet")

    labels = {group["label"] for group in detail["color_groups"]}
    check(labels == {"blue", "red"}, f"color labels are blue/red (got {labels})")

    for hold in detail["holds"]:
        bbox = hold["bbox"]
        check(0 <= bbox["x"] <= 1 and 0 < bbox["w"] <= 1, "hold bbox normalized")
        check(hold["confidence"] is not None and 0 <= hold["confidence"] <= 1, "hold confidence in range")
        check(hold["source"] == "ai", "detected holds come from ai")

    # 4. Stream the stored image back.
    image_resp = client.get(detail["image_url"])
    check(image_resp.status_code == 200, "image streaming works")
    check(image_resp.headers["content-type"].startswith("image/"), "image content type set")
    check(image_resp.content == image_bytes, "streamed bytes match upload")

    # 5. Generate Beta for the largest color group.
    groups = sorted(detail["color_groups"], key=lambda g: -g["hold_count"])
    route_group = groups[0]
    check(route_group["hold_count"] >= 2, "largest group has multiple holds")

    beta_resp = client.post(
        f"/api/v1/analyses/{analysis_id}/beta",
        json={"color_group_id": route_group["id"]},
    )
    check(beta_resp.status_code == 200, f"beta generated ({beta_resp.status_code})")
    beta = beta_resp.json()
    check(len(beta["steps"]) == route_group["hold_count"], "one step per hold in group")
    check([s["position"] for s in beta["steps"]] == list(range(1, len(beta["steps"]) + 1)), "positions sequential")
    check(0 < beta["overall_confidence"] <= 1, "overall confidence in range")
    check(len(beta["notes"]) > 0, "uncertainty notes present")
    check(beta["confirmed"] is False, "beta starts unconfirmed")

    hold_ids = {h["id"] for h in detail["holds"]}
    for step in beta["steps"]:
        check(step["hold_id"] in hold_ids, "step references an existing hold")

    # 6. Detail now includes the beta.
    detail = client.get(f"/api/v1/analyses/{analysis_id}").json()
    check(detail["beta"] is not None, "detail includes beta")

    # 7. Confirm the beta.
    confirm_resp = client.patch(
        f"/api/v1/analyses/{analysis_id}/beta",
        json={"confirmed": True},
    )
    check(confirm_resp.status_code == 200, "beta confirm accepted")
    check(confirm_resp.json()["confirmed"] is True, "beta confirmed")

    # 8. Deleting a hold invalidates the beta.
    victim = detail["holds"][0]
    holds_before = len(detail["holds"])
    delete_resp = client.delete(f"/api/v1/analyses/{analysis_id}/holds/{victim['id']}")
    check(delete_resp.status_code == 204, "hold deleted")
    detail = client.get(f"/api/v1/analyses/{analysis_id}").json()
    check(detail["beta"] is None, "correction invalidated beta")
    check(len(detail["holds"]) == holds_before - 1, "hold count decreased")

    # 9. Re-generate, then regroup a hold (invalidates again).
    beta_resp = client.post(
        f"/api/v1/analyses/{analysis_id}/beta",
        json={"color_group_id": route_group["id"]},
    )
    check(beta_resp.status_code == 200, "beta regenerated after delete")

    other_group = next(g for g in detail["color_groups"] if g["id"] != route_group["id"])
    movable = next(h for h in detail["holds"] if h["source"] == "ai")
    patch_resp = client.patch(
        f"/api/v1/analyses/{analysis_id}/holds/{movable['id']}",
        json={"color_group_id": other_group["id"]},
    )
    check(patch_resp.status_code == 200, "hold regrouped")
    check(patch_resp.json()["color_group_id"] == other_group["id"], "regroup applied")
    detail = client.get(f"/api/v1/analyses/{analysis_id}").json()
    check(detail["beta"] is None, "regroup invalidated beta")

    # 10. Add a hold manually (invalidates beta, source=user).
    add_resp = client.post(
        f"/api/v1/analyses/{analysis_id}/holds",
        json={"x": 0.5, "y": 0.5, "w": 0.05, "h": 0.04, "color_group_id": route_group["id"]},
    )
    check(add_resp.status_code == 201, "hold added")
    added = add_resp.json()
    check(added["source"] == "user", "added hold marked user")
    check(added["confidence"] is None, "user hold has no confidence")

    # 11. Validation errors are structured.
    bad_upload = client.post("/api/v1/uploads", files={"image": ("x.png", b"not an image", "image/png")})
    check(bad_upload.status_code == 400, f"bad image rejected ({bad_upload.status_code})")
    check("error" in bad_upload.json(), "error body structured")

    missing = client.get(f"/api/v1/analyses/00000000-0000-0000-0000-000000000000")
    check(missing.status_code == 404, "missing analysis returns 404")

    # 12. Listing includes the analysis.
    listing = client.get("/api/v1/analyses?limit=5")
    check(listing.status_code == 200, "analysis list works")
    ids = [item["id"] for item in listing.json()["items"]]
    check(analysis_id in ids, "created analysis appears in list")

    # 13. AVIF upload round-trip against a real sample photo.
    avif_path = Path(__file__).resolve().parents[1] / "assets" / "DSC_0546.png"
    check(avif_path.is_file(), "AVIF sample photo present in assets/")
    avif_upload = client.post(
        "/api/v1/uploads",
        files={"image": ("wall.avif", avif_path.read_bytes(), "image/avif")},
    )
    check(avif_upload.status_code == 201, f"AVIF upload accepted ({avif_upload.status_code})")
    check(avif_upload.json()["content_type"] == "image/avif", "AVIF content type stored")
    avif_analysis = client.post(
        "/api/v1/analyses", json={"upload_id": avif_upload.json()["id"]}
    )
    check(avif_analysis.status_code == 201, "AVIF analysis scheduled")
    avif_id = avif_analysis.json()["id"]
    avif_detail: dict = {}
    deadline = time.monotonic() + POLL_TIMEOUT_SECONDS
    while time.monotonic() < deadline:
        avif_detail = client.get(f"/api/v1/analyses/{avif_id}").json()
        if avif_detail["status"] in ("completed", "failed"):
            break
        time.sleep(1.0)
    check(
        avif_detail["status"] == "completed",
        f"AVIF analysis completed ({avif_detail.get('status')}: {avif_detail.get('error')})",
    )
    check(len(avif_detail.get("holds", [])) >= 5, "AVIF photo has detected holds")
    check(len(avif_detail.get("color_groups", [])) >= 3, "AVIF photo has color groups")

    print("\nE2E PASSED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
