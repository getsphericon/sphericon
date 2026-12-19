namespace Fixture;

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

// A spread of a spread, with a member of its own.
enum SpreadTwice {
  ...Spread,
  more,
}

// The spread enum is a superset of the one it spreads: not a copy of it.
enum Wide {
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
