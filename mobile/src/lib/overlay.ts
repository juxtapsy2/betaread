import type { BBox } from '@/types/api';

/** Rect where the image is rendered inside the container (contain fit). */
export interface ImageRect {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface PixelBox {
  left: number;
  top: number;
  width: number;
  height: number;
}

/**
 * Compute the letterboxed rect of an image with the given intrinsic size
 * rendered with `contain` semantics inside a container.
 */
export function computeImageRect(
  containerWidth: number,
  containerHeight: number,
  imageWidth: number,
  imageHeight: number,
): ImageRect {
  if (containerWidth <= 0 || containerHeight <= 0 || imageWidth <= 0 || imageHeight <= 0) {
    return { x: 0, y: 0, width: 0, height: 0 };
  }

  const scale = Math.min(containerWidth / imageWidth, containerHeight / imageHeight);
  const width = imageWidth * scale;
  const height = imageHeight * scale;
  return {
    x: (containerWidth - width) / 2,
    y: (containerHeight - height) / 2,
    width,
    height,
  };
}

/** Convert a normalized bbox into absolute pixel coordinates within the rect. */
export function toPixelBox(rect: ImageRect, bbox: BBox): PixelBox {
  return {
    left: rect.x + bbox.x * rect.width,
    top: rect.y + bbox.y * rect.height,
    width: bbox.w * rect.width,
    height: bbox.h * rect.height,
  };
}

/**
 * Convert a touch location inside the container into normalized image
 * coordinates. Returns null when the touch lands outside the rendered image.
 */
export function normalizedTap(
  rect: ImageRect,
  locationX: number,
  locationY: number,
): { x: number; y: number } | null {
  if (rect.width <= 0 || rect.height <= 0) {
    return null;
  }
  const x = (locationX - rect.x) / rect.width;
  const y = (locationY - rect.y) / rect.height;
  if (x < 0 || x > 1 || y < 0 || y > 1) {
    return null;
  }
  return { x, y };
}

/** Centered box of the given normalized size around a tap point. */
export function centeredBox(x: number, y: number, size: number): BBox {
  const half = size / 2;
  const left = Math.min(Math.max(0, x - half), 1 - size);
  const top = Math.min(Math.max(0, y - half), 1 - size);
  return { x: left, y: top, w: size, h: size };
}

export function rgbToCss(rgb: [number, number, number]): string {
  return `rgb(${rgb[0]}, ${rgb[1]}, ${rgb[2]})`;
}
