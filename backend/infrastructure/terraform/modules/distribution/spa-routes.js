// Serves the SPA for its routes (/callback, /logout...). Paths with a file extension are left
// untouched, so a missing asset keeps its 404 status.
function handler(event) {
  var request = event.request;
  var file = request.uri.substring(request.uri.lastIndexOf('/') + 1);
  if (file.indexOf('.') === -1) {
    request.uri = '/index.html';
  }
  return request;
}
