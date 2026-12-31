// The headers of a sample request to the external API. The reader puts their own token in it.
export const SAMPLE_HEADERS = [
  'Authorization: Bearer WORKSPACE_API_TOKEN',
  'Content-Type: application/json',
]

// A sample POST to the external API, as a curl command.
export function apiCurlCommand(url: string, body: object) {
  return [
    `curl -X POST "${url}" \\`,
    ...SAMPLE_HEADERS.map((header) => `  -H "${header}" \\`),
    `  --data '${JSON.stringify(body, null, 2)}'`,
  ].join('\n')
}
