namespace Fixture;

enum Reason {
  /** Documented, with a comma, in the text */
  one,

  two: "2",
  @doc("a, b") three,
  four,
}

// A full copy in another order, with an extra member.
enum CopyWithExtra {
  three,
  two: "2",
  extra,
  four,
  one,
}

// The same members as Reason under another name: the later declaration is the copy.
enum Twin {
  one,
  two: "2",
  three,
  four,
}
