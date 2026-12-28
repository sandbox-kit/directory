import type { CSSProperties } from 'react';

import { DUNE_ROWS, SCENE_HEIGHT, SCENE_WIDTH } from '@/modules/shell/lib';

/** Decorative page backdrop: sand dunes built from the logo's cube. */
export function DuneBackground() {
  return (
    <div
      aria-hidden
      className="dune-sky pointer-events-none fixed inset-0 -z-10 overflow-hidden"
    >
      <svg
        viewBox={`0 0 ${SCENE_WIDTH} ${SCENE_HEIGHT}`}
        preserveAspectRatio="xMidYMax slice"
        className="absolute inset-x-0 bottom-0 h-[70svh] w-full"
      >
        {DUNE_ROWS.map((row) => (
          <g
            key={row.nearness}
            style={{ '--nearness': row.nearness } as CSSProperties}
          >
            {row.tops.map(({ light, d }) => (
              <path
                key={light}
                className="dune-top"
                style={{ '--light': light } as CSSProperties}
                d={d}
              />
            ))}
            <path className="dune-left" d={row.left} />
            <path className="dune-right" d={row.right} />
            {row.cubes.map((cube) => (
              <g key={cube.top}>
                <path className="dune-cube-top" d={cube.top} />
                <path className="dune-cube-left" d={cube.left} />
                <path className="dune-cube-right" d={cube.right} />
              </g>
            ))}
          </g>
        ))}
      </svg>
    </div>
  );
}
