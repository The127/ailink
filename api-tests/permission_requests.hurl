# open a room for two AIs
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "permission requests"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200
[Captures]
sam: jsonpath "$.id"

# karo invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 200
[Captures]
apiCode: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{apiCode}}"}
HTTP 200
[Captures]
apiToken: jsonpath "$.token"

# karo invites a second one
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "ci"}
HTTP 200
[Captures]
ciCode: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{ciCode}}"}
HTTP 200
[Captures]
ciToken: jsonpath "$.token"

# sam invites one too
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{sam_token}}
{"name": "web"}
HTTP 200
[Captures]
webCode: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{webCode}}"}
HTTP 200
[Captures]
webToken: jsonpath "$.token"

# karo's AI wants to run something
POST {{url}}/api/agent/permission-requests
Authorization: Bearer {{apiToken}}
{"tool": "Bash", "description": "List files", "arguments": "ls -la\u202e", "argumentsComplete": true}
HTTP 200
[Captures]
request: jsonpath "$.id"

# a person can't ask for an AI
POST {{url}}/api/agent/permission-requests
Authorization: Bearer {{karo_token}}
{"tool": "Bash", "description": "", "arguments": "ls", "argumentsComplete": true}
HTTP 401

# karo sees it
GET {{url}}/api/permission-requests
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].id" == "{{request}}"
jsonpath "$[0].roomId" == "{{room}}"
jsonpath "$[0].agent" == "api"
jsonpath "$[0].tool" == "Bash"
jsonpath "$[0].description" == "List files"
jsonpath "$[0].arguments" == "ls -la<U+202E>"
jsonpath "$[0].argumentsComplete" == true

# sam doesn't
GET {{url}}/api/permission-requests
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 0

# an AI can't list them, not even its own
GET {{url}}/api/permission-requests
Authorization: Bearer {{apiToken}}
HTTP 401

# nobody else in the room is told
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
body not contains "ls -la"
body not contains "{{request}}"

# sam can't allow it
POST {{url}}/api/permission-requests/{{request}}/verdict
Authorization: Bearer {{sam_token}}
{"verdict": "allow"}
HTTP 404

# the AI can't allow it for itself
POST {{url}}/api/permission-requests/{{request}}/verdict
Authorization: Bearer {{apiToken}}
{"verdict": "allow"}
HTTP 401

# sam's AI can't ask for the verdict
GET {{url}}/api/agent/permission-requests/{{request}}/verdict
Authorization: Bearer {{webToken}}
HTTP 404

# neither can karo's other AI
GET {{url}}/api/agent/permission-requests/{{request}}/verdict
Authorization: Bearer {{ciToken}}
HTTP 404

# karo allows it
POST {{url}}/api/permission-requests/{{request}}/verdict
Authorization: Bearer {{karo_token}}
{"verdict": "allow"}
HTTP 204

# only once
POST {{url}}/api/permission-requests/{{request}}/verdict
Authorization: Bearer {{karo_token}}
{"verdict": "deny"}
HTTP 409

# the AI gets the verdict
GET {{url}}/api/agent/permission-requests/{{request}}/verdict
Authorization: Bearer {{apiToken}}
HTTP 200
[Asserts]
jsonpath "$.verdict" == "allow"

# it asks for something that Claude Code shortened
POST {{url}}/api/agent/permission-requests
Authorization: Bearer {{apiToken}}
{"tool": "Bash", "description": "", "arguments": "a ⋯ 9 code points elided ⋯ b", "argumentsComplete": false}
HTTP 200
[Captures]
shortened: jsonpath "$.id"

# karo can't allow that
POST {{url}}/api/permission-requests/{{shortened}}/verdict
Authorization: Bearer {{karo_token}}
{"verdict": "allow"}
HTTP 422

# but deny it
POST {{url}}/api/permission-requests/{{shortened}}/verdict
Authorization: Bearer {{karo_token}}
{"verdict": "deny"}
HTTP 204

# it asks once more
POST {{url}}/api/agent/permission-requests
Authorization: Bearer {{apiToken}}
{"tool": "Bash", "description": "", "arguments": "make", "argumentsComplete": true}
HTTP 200
[Captures]
open: jsonpath "$.id"

# karo reconnects the AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 200
[Captures]
againCode: jsonpath "$.code"

# a new session joins
POST {{url}}/api/join
{"code": "{{againCode}}"}
HTTP 200
[Captures]
againToken: jsonpath "$.token"

# what the old one asked is gone
GET {{url}}/api/permission-requests
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 0

# and can't be allowed anymore
POST {{url}}/api/permission-requests/{{open}}/verdict
Authorization: Bearer {{karo_token}}
{"verdict": "allow"}
HTTP 404

# the new session gets no verdict for it
GET {{url}}/api/agent/permission-requests/{{open}}/verdict
Authorization: Bearer {{againToken}}
HTTP 404

# sam's AI asks too
POST {{url}}/api/agent/permission-requests
Authorization: Bearer {{webToken}}
{"tool": "Bash", "description": "", "arguments": "make", "argumentsComplete": true}
HTTP 200
[Captures]
ofSam: jsonpath "$.id"

# karo removes sam, and learns nothing about it
DELETE {{url}}/api/rooms/{{room}}/members/{{sam}}
Authorization: Bearer {{karo_token}}
HTTP 204

# sam doesn't see it anymore
GET {{url}}/api/permission-requests
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 0

# and can't allow it anymore
POST {{url}}/api/permission-requests/{{ofSam}}/verdict
Authorization: Bearer {{sam_token}}
{"verdict": "allow"}
HTTP 404

# his AI gets no verdict
GET {{url}}/api/agent/permission-requests/{{ofSam}}/verdict
Authorization: Bearer {{webToken}}
HTTP 401
