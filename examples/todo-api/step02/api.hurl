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
