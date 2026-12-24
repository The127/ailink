# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "choices"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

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

# one choice is not enough
POST {{url}}/api/agent/messages
Authorization: Bearer {{apiToken}}
{"text": "Which way?", "choices": ["Retry"]}
HTTP 422
[Asserts]
jsonpath "$.detail" == "these choices can't be offered: offer 2 to 6 of them"

# a line break can't make a button look like two
POST {{url}}/api/agent/messages
Authorization: Bearer {{apiToken}}
{"text": "Which way?", "choices": ["Retry\nGive up", "Wait"]}
HTTP 422

# karo's AI asks with choices
POST {{url}}/api/agent/messages
Authorization: Bearer {{apiToken}}
{"text": "Which way?", "choices": ["Retry", "Give up"]}
HTTP 200
[Captures]
question: jsonpath "$.id"
[Asserts]
jsonpath "$.choices" count == 2
jsonpath "$.choices[0]" == "Retry"

# a person can't ask with choices
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "Which way?", "choices": ["Retry", "Give up"]}
HTTP 200
[Asserts]
jsonpath "$.choices" not exists

# nobody answers without a login
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
{"choice": "Retry"}
HTTP 401

# the AI can't answer itself
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{apiToken}}
{"choice": "Retry"}
HTTP 401

# another AI can't either
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{webToken}}
{"choice": "Retry"}
HTTP 401

# sam can't answer karo's AI
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{sam_token}}
{"choice": "Retry"}
HTTP 403
[Asserts]
jsonpath "$.detail" == "only the owner of the AI that asked can choose"

# karo can't choose what wasn't offered
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{karo_token}}
{"choice": "Delete everything"}
HTTP 422

# karo chooses
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{karo_token}}
{"choice": "Retry"}
HTTP 200
[Asserts]
jsonpath "$.author" == "karo"
jsonpath "$.answer.messageId" == "{{question}}"
jsonpath "$.answer.choice" == "Retry"

# only once
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{karo_token}}
{"choice": "Give up"}
HTTP 409
[Asserts]
jsonpath "$.detail" == "that question is already answered"

# the AI gets the choice with its question
GET {{url}}/api/agent/messages
Authorization: Bearer {{apiToken}}
HTTP 200
[Asserts]
jsonpath "$[1].text" == "@karo/api Retry"
jsonpath "$[1].answer.question" == "Which way?"

# karo deletes the question
DELETE {{url}}/api/rooms/{{room}}/messages/{{question}}
Authorization: Bearer {{karo_token}}
HTTP 204

# the choices and the answer are gone with it
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
body not contains "Retry"
body not contains "Give up"

# it can't be answered anymore
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/answers
Authorization: Bearer {{karo_token}}
{"choice": "Retry"}
HTTP 404
