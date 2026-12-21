// Building an Intl formatter costs far more than using one, and a table writes a number or a
// percentage per cell: each formatter is built once per locale and options, then kept. The dates
// keep theirs in datetime.ts, which imports nothing of ours.
function builtOnce<Options, Format>(build: (locale: string, options: Options) => Format) {
  const built = new Map<string, Format>()
  return (locale: string, options: Options): Format => {
    const key = JSON.stringify([locale, options])
    let format = built.get(key)
    if (format === undefined) {
      format = build(locale, options)
      built.set(key, format)
    }
    return format
  }
}

export const numberFormat = builtOnce(
  (locale, options: Intl.NumberFormatOptions) => new Intl.NumberFormat(locale, options),
)

export const listFormat = builtOnce(
  (locale, options: Intl.ListFormatOptions) => new Intl.ListFormat(locale, options),
)

export const durationFormat = builtOnce(
  (locale, options: Intl.DurationFormatOptions) => new Intl.DurationFormat(locale, options),
)
