// The one PUT the external document allows (ADR 0330): it sets a value that can be absent, a
// sub-resource such as a Connection's order subscription or a Broadcast's segment. Its last path
// segment is static (not a `{param}`, which would be a resource addressed by its id), and the same
// path has GET and DELETE. A resource is updated with PATCH, never replaced.
function getSchema() {
  return { name: 'putOnlySetsAbsentValue' }
}

function runRule(input, options, context) {
  var results = []
  Object.keys(input || {}).forEach(function (path) {
    var item = input[path]
    if (!item?.put) {
      return
    }
    var segments = path.split('/')
    var last = segments[segments.length - 1]
    if (/^\{.*\}$/.test(last)) {
      results.push({
        message: 'PUT ' + path + ' replaces a resource addressed by its id; update it with PATCH',
        path: "$.paths['" + path + "'].put",
      })
    } else if (!item.get || !item.delete) {
      results.push({
        message:
          'PUT ' + path + ' sets a value that can be absent, so the path also has GET and DELETE',
        path: "$.paths['" + path + "'].put",
      })
    }
  })
  return results
}
