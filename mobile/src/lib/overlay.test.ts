import { centeredBox, computeImageRect, normalizedTap, rgbToCss, toPixelBox } from './overlay';

describe('computeImageRect', () => {
  it('letterboxes a portrait image in a wider container', () => {
    // Container 300x400, image 600x1200 (1:2). Height-constrained.
    const rect = computeImageRect(300, 400, 600, 1200);
    expect(rect.height).toBeCloseTo(400);
    expect(rect.width).toBeCloseTo(200);
    expect(rect.x).toBeCloseTo(50);
    expect(rect.y).toBeCloseTo(0);
  });

  it('letterboxes a landscape image in a taller container', () => {
    const rect = computeImageRect(300, 400, 800, 400);
    expect(rect.width).toBeCloseTo(300);
    expect(rect.height).toBeCloseTo(150);
    expect(rect.x).toBeCloseTo(0);
    expect(rect.y).toBeCloseTo(125);
  });

  it('returns a zero rect for degenerate inputs', () => {
    expect(computeImageRect(0, 100, 50, 50)).toEqual({ x: 0, y: 0, width: 0, height: 0 });
    expect(computeImageRect(100, 100, 0, 50)).toEqual({ x: 0, y: 0, width: 0, height: 0 });
  });
});

describe('toPixelBox', () => {
  it('maps normalized coordinates into the rect', () => {
    const rect = { x: 50, y: 0, width: 200, height: 400 };
    const box = toPixelBox(rect, { x: 0.5, y: 0.25, w: 0.1, h: 0.2 });
    expect(box.left).toBeCloseTo(150);
    expect(box.top).toBeCloseTo(100);
    expect(box.width).toBeCloseTo(20);
    expect(box.height).toBeCloseTo(80);
  });
});

describe('normalizedTap', () => {
  const rect = { x: 50, y: 0, width: 200, height: 400 };

  it('converts a tap inside the image', () => {
    expect(normalizedTap(rect, 150, 200)).toEqual({ x: 0.5, y: 0.5 });
  });

  it('returns null outside the image', () => {
    expect(normalizedTap(rect, 10, 10)).toBeNull();
    expect(normalizedTap(rect, 260, 10)).toBeNull();
  });

  it('returns null for an empty rect', () => {
    expect(normalizedTap({ x: 0, y: 0, width: 0, height: 0 }, 1, 1)).toBeNull();
  });
});

describe('centeredBox', () => {
  it('centers the box on the tap point', () => {
    const box = centeredBox(0.5, 0.5, 0.1);
    expect(box).toEqual({ x: 0.45, y: 0.45, w: 0.1, h: 0.1 });
  });

  it('clamps the box inside the image near edges', () => {
    expect(centeredBox(0.01, 0.99, 0.1)).toEqual({ x: 0, y: 0.9, w: 0.1, h: 0.1 });
  });
});

describe('rgbToCss', () => {
  it('formats rgb tuples', () => {
    expect(rgbToCss([10, 20, 30])).toBe('rgb(10, 20, 30)');
  });
});
