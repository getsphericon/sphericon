namespace Sphericon;

enum Reason {
  /** Documented, with a comma, in the text */
  one,
  two: "2",
  @doc("a, b") three,
  four,
}

// A full copy, in another order and with an extra member.
enum CopyWithExtra {
  three,
  two: "2",
  extra,
  four,
  one,
}

// The same members as Reason under another name.
enum Twin {
  one,
  two: "2",
  three,
  four,
}
