namespace Sphericon;

/** How reliably a reported figure describes a recipient's engagement */
enum FigureConfidence {
  /** Privacy proxies and blocked images make opens an unreliable signal */
  low,
}

/** An open count and the confidence in its signal */
model OpenCount {
  value: int32;
  confidence: FigureConfidence;
}

/** An open rate and the confidence in its signal */
model OpenRate {
  value: float32;
  confidence: FigureConfidence;
}
