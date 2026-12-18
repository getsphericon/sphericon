namespace Sphericon;

enum Reason {
  one,
  two: "2",
  three,
  four,
}

// A spread.
enum Spread {
  ...Reason,
  extra,
}

// A partial overlap.
enum Partial {
  one,
  two: "2",
  other,
}

// Same names, other explicit values.
enum Differs {
  one,
  two: "II",
  three,
  four,
}

/* a block comment mentioning enum Reason { one, two } is no enum */
// enum Ghost { one, two: "2", three }
// Fewer members than a copy needs.
enum Triple {
  one,
  two,
  three,
}

enum TripleCopy {
  one,
  two,
  three,
  more,
}
