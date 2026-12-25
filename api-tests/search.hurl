# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "search"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo writes something
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "it says ZEBRA_42 again"}
HTTP 200
[Captures]
message: jsonpath "$.id"

# karo finds it by a part of the text, in any case
POST {{url}}/api/message-search
Authorization: Bearer {{karo_token}}
{"text": "zebra_4"}
HTTP 200
[Asserts]
jsonpath "$.hasMore" == false
jsonpath "$.messages" count == 1
jsonpath "$.messages[0].roomId" == "{{room}}"
jsonpath "$.messages[0].roomName" == "search"
jsonpath "$.messages[0].messageId" == "{{message}}"
jsonpath "$.messages[0].author" == "karo"
jsonpath "$.messages[0].sentAt" exists
jsonpath "$.messages[0].excerpt" == "it says ZEBRA_42 again"

# sam isn't in the room and finds nothing
POST {{url}}/api/message-search
Authorization: Bearer {{sam_token}}
{"text": "zebra_4"}
HTTP 200
[Asserts]
jsonpath "$.hasMore" == false
jsonpath "$.messages" count == 0

# an underscore only finds an underscore
POST {{url}}/api/message-search
Authorization: Bearer {{karo_token}}
{"text": "zebra_42_"}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 0

# two characters are too few
POST {{url}}/api/message-search
Authorization: Bearer {{karo_token}}
{"text": "ze"}
HTTP 422
[Asserts]
jsonpath "$.errors[0].location" == "body.text"

# karo deletes the message
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{karo_token}}
HTTP 204

# nobody finds it anymore
POST {{url}}/api/message-search
Authorization: Bearer {{karo_token}}
{"text": "zebra_4"}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 0
