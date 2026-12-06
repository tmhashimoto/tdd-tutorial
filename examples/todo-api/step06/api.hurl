# 仕様1: 正しいユーザー名とパスワードでログインすると、トークンが返る
POST {{base_url}}/login
{
  "username": "alice",
  "password": "secret"
}
HTTP 200
[Captures]
token: jsonpath "$.token"
[Asserts]
jsonpath "$.token" isString

# 仕様2: パスワードが違うとログインできない
POST {{base_url}}/login
{
  "username": "alice",
  "password": "wrong"
}
HTTP 401

# 仕様3: トークンなしでは TODO を作れない
POST {{base_url}}/todos
{
  "title": "牛乳を買う"
}
HTTP 401

# 仕様4: トークン付きで作った TODO は、id で取得できる
# 2件目を作ってから1件目を取得する。1件しか作らないと、id が常に同じ実装でも通ってしまう。
POST {{base_url}}/todos
Authorization: Bearer {{token}}
{
  "title": "牛乳を買う"
}
HTTP 201
[Captures]
milk_id: jsonpath "$.id"
[Asserts]
jsonpath "$.title" == "牛乳を買う"

POST {{base_url}}/todos
Authorization: Bearer {{token}}
{
  "title": "卵を買う"
}
HTTP 201

GET {{base_url}}/todos/{{milk_id}}
Authorization: Bearer {{token}}
HTTP 200
[Asserts]
jsonpath "$.title" == "牛乳を買う"
