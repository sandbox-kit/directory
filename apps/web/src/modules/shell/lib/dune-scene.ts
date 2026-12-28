/**
 * Geometry for the dune background: an isometric height field built from the
 * same cube as the logo. It is deterministic, so it is computed once.
 *
 * Columns are grouped by depth. Columns at one depth never overlap, so each row
 * needs only one path per tone, and drawing rows back to front hides
 * whatever sits behind a taller dune.
 */
export const SCENE_WIDTH = 2400;
export const SCENE_HEIGHT = 640;

const HALF_WIDTH = 20;
const HALF_DEPTH = 11.5;
const BLOCK = 23;
const HORIZON = 312;
const ROW_COUNT = 50;
const HALF_COLUMNS = SCENE_WIDTH / 2 / HALF_WIDTH + 1;

/** Cubes resting on the sand: [column offset from center, row]. */
const CUBES: readonly (readonly [column: number, row: number])[] = [
  [-27, 13],
  [-20, 22],
  [-18, 22],
  [-7, 27],
  [6, 34],
  [21, 17],
  [28, 26],
  [44, 20],
  [-45, 25],
];

export type CubeFaces = Readonly<{ top: string; left: string; right: string }>;

export type DuneRow = Readonly<{
  /** 0 at the horizon, 1 in the foreground. */
  nearness: number;
  /** Top faces grouped by how much light their slope catches. */
  tops: readonly Readonly<{ light: number; d: string }>[];
  left: string;
  right: string;
  cubes: readonly CubeFaces[];
}>;

/** Number of tones between a fully shaded and a fully lit slope. */
const LIGHT_STEPS = 8;

function smoothstep(from: number, to: number, value: number): number {
  const t = Math.min(1, Math.max(0, (value - from) / (to - from)));
  return t * t * (3 - 2 * t);
}

function duneHeight(column: number, row: number): number {
  const x = column * HALF_WIDTH;
  const y = row * HALF_DEPTH;
  // Low in the middle, behind the page content, and rising toward both sides.
  const basin = smoothstep(180, 900, Math.abs(x + 40));
  const ridge = Math.sin(x / 210 + y / 120 + Math.sin(y / 95) * 0.9);
  const ripple = Math.sin(x / 88 - y / 61 + 1.4);
  // A little unevenness per column keeps the blocks distinct on flat sand.
  const grain =
    Math.abs(Math.sin(column * 12.9898 + row * 78.233) * 43758.5453) % 1;
  const height =
    basin * 105 +
    (ridge + 1) * (18 + basin * 30) +
    (ripple + 1) * 8 +
    grain * 3.5;
  return Math.round(height * 10) / 10;
}

/** Light comes from the right: slopes falling to the right are lit. */
function slopeLight(column: number, row: number): number {
  const fall = duneHeight(column - 2, row) - duneHeight(column + 2, row);
  const light = Math.min(1, Math.max(0, 0.5 + fall / 60));
  return Math.round(light * LIGHT_STEPS) / LIGHT_STEPS;
}

function round(value: number): number {
  return Math.round(value * 10) / 10;
}

function topFace(x: number, y: number): string {
  return `M${x} ${round(y)}l${HALF_WIDTH} ${HALF_DEPTH}l${-HALF_WIDTH} ${HALF_DEPTH}l${-HALF_WIDTH} ${-HALF_DEPTH}z`;
}

function sideFace(x: number, y: number, height: number, side: -1 | 1): string {
  return `M${x} ${round(y + HALF_DEPTH * 2)}l${side * HALF_WIDTH} ${-HALF_DEPTH}v${round(height)}l${-side * HALF_WIDTH} ${HALF_DEPTH}z`;
}

function buildCube(column: number, row: number): CubeFaces {
  const x = SCENE_WIDTH / 2 + column * HALF_WIDTH;
  const y = HORIZON + row * HALF_DEPTH - duneHeight(column, row) - BLOCK;
  return {
    top: topFace(x, y),
    left: sideFace(x, y, BLOCK, -1),
    right: sideFace(x, y, BLOCK, 1),
  };
}

function buildRow(row: number): DuneRow {
  const tops = new Map<number, string>();
  let left = '';
  let right = '';

  // Neighboring rows are offset by half a tile, so columns advance in twos.
  const parity = row % 2;
  const start = -Math.ceil(HALF_COLUMNS / 2) * 2 + parity;
  for (let column = start; column <= HALF_COLUMNS; column += 2) {
    const height = duneHeight(column, row);
    const x = SCENE_WIDTH / 2 + column * HALF_WIDTH;
    const y = HORIZON + row * HALF_DEPTH - height;
    const light = slopeLight(column, row);
    tops.set(light, (tops.get(light) ?? '') + topFace(x, y));

    // A side only shows where the column in front of it is lower.
    const leftDrop = height - duneHeight(column - 1, row + 1);
    const rightDrop = height - duneHeight(column + 1, row + 1);
    if (leftDrop > 0) left += sideFace(x, y, leftDrop, -1);
    if (rightDrop > 0) right += sideFace(x, y, rightDrop, 1);
  }

  return {
    nearness: row / (ROW_COUNT - 1),
    tops: Array.from(tops, ([light, d]) => ({ light, d })),
    left,
    right,
    cubes: CUBES.filter(([, cubeRow]) => cubeRow === row).map(([column]) =>
      // Snap to the row's half-tile offset so the cube sits squarely on a column.
      buildCube(column + (Math.abs(column) % 2 === parity ? 0 : 1), row),
    ),
  };
}

export const DUNE_ROWS: readonly DuneRow[] = Array.from(
  { length: ROW_COUNT },
  (_, row) => buildRow(row),
);
