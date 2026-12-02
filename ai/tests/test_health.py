from fastapi.testclient import TestClient

from app.main import app

client = TestClient(app)


def test_live_returns_ok() -> None:
    response = client.get("/internal/v1/health/live")
    assert response.status_code == 200
    body = response.json()
    assert body["status"] == "ok"
    assert body["service"] == "betaread-ai"


def test_ready_returns_ok() -> None:
    response = client.get("/internal/v1/health/ready")
    assert response.status_code == 200
    assert response.json()["status"] == "ready"


def test_unknown_route_returns_404() -> None:
    response = client.get("/internal/v1/nope")
    assert response.status_code == 404
