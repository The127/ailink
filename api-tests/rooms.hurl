# open a room
POST {{url}}/api/rooms
Cookie: ailink_session={{karo_session}}
{"name": "  login fails  "}
HTTP 200
[Captures]
room: jsonpath "$.id"
[Asserts]
jsonpath "$.name" == "login fails"
jsonpath "$.openedBy" == "karo"

# it shows in the list
GET {{url}}/api/rooms
Cookie: ailink_session={{sam_session}}
HTTP 200
[Asserts]
jsonpath "$[*].id" contains "{{room}}"

# the author comes from the login, not from the body
POST {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{sam_session}}
{"text": "hi", "author": "karo"}
HTTP 200
[Asserts]
jsonpath "$.author" == "sam"

# the thread is read from a message on
GET {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{karo_session}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].text" == "hi"

# a blank room name is refused
POST {{url}}/api/rooms
Cookie: ailink_session={{karo_session}}
{"name": "  "}
HTTP 400

# a blank message is refused
POST {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{karo_session}}
{"text": " \n "}
HTTP 400

# something that is not JSON is refused
POST {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{karo_session}}
`hello`
HTTP 400

# a room number that is no number is refused
GET {{url}}/api/rooms/x/messages
Cookie: ailink_session={{karo_session}}
HTTP 400

# without after, the thread is read from the start
GET {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{karo_session}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

# something that is no ID is refused
GET {{url}}/api/rooms/{{room}}/messages?after=1
Cookie: ailink_session={{karo_session}}
HTTP 400

# posting to a room that isn't there
POST {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/messages
Cookie: ailink_session={{karo_session}}
{"text": "hi"}
HTTP 404

# reading a room that isn't there
GET {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/messages
Cookie: ailink_session={{karo_session}}
HTTP 404
