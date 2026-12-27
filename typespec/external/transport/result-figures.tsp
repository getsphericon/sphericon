import "./scalars.tsp";

namespace Sphericon;

/** A report's figure of one Result over its messages (ADR 0404) */
model WorkspaceResultFigure {
  /** Credited Events */
  count: int32;

  /** Share of tracked messages with one (0-1) */
  rate: float32;

  /** Share of the past credited, while partial */
  counting: float32 | null;
}

/** One Result's figure */
model WorkspaceResultNamedFigure {
  resultId: EntityId;
  name: Name;
  ...WorkspaceResultFigure;
}
