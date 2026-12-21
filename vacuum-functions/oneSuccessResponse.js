// An operation answers with one 2xx response (ADR 0330): two successes mean two meanings for one URL.
function getSchema() {
  return { name: 'oneSuccessResponse' }
}

function runRule(input, options, context) {
  var codes = Object.keys(input || {})
    .sort()
    .filter(function (code) {
      return code.startsWith('2')
    })
  if (codes.length > 1) {
    return [{ message: 'more than one 2xx response: ' + codes.join(', ') }]
  }
  return []
}
