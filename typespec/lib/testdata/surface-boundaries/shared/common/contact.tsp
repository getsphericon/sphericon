model Contact {
  email: string;
}

enum ContactState {
  active,
}

@pattern("^[0-9]+$")
scalar ContactNumber extends string;
