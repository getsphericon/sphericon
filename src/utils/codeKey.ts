type Joined<
  S extends string,
  Separator extends string,
> = S extends `${infer Head}${Separator}${infer Tail}`
  ? `${Head}${Capitalize<Joined<Tail, Separator>>}`
  : S

// CodeKey is the catalog key of a contract code's words: `sending_domain.create` is worded under
// `sendingDomainCreate`, which es-toolkit's camelCase finds at run time. A catalog section read as
// a Record<CodeKey<Enum>, string> makes the compiler check that every member of the enum has its
// words.
export type CodeKey<S extends string> = Joined<Joined<S, '_'>, '.'>
