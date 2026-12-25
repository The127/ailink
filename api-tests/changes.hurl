# waiting for changes needs a login
GET {{url}}/api/changes
HTTP 401

# the first request names every list
GET {{url}}/api/changes
Authorization: Bearer {{karo_token}}
HTTP 200
[Captures]
mark: jsonpath "$.mark"
[Asserts]
jsonpath "$.lists" count == 7
jsonpath "$.lists" contains "rooms"
jsonpath "$.lists" contains "permission-requests"

# karo opens a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "changes"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# the next request says at once that the rooms changed. The other files run at the
# same time and change other lists too.
GET {{url}}/api/changes?mark={{mark}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
duration < 20000
jsonpath "$.lists" contains "rooms"
jsonpath "$.mark" != "{{mark}}"

# a mark that the server doesn't know, like after a restart, gets every list
GET {{url}}/api/changes?mark=from-before
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.lists" count == 7
