Simple service to monitor URL availability and notify through Telegram message to private chat.
Use as Docker container.

Only GET HTTP Method for monitoring URL is supported.

List of Env variables to config service:
- CHAT_ID - 1 or more Telegram chat ids. `1234` or `1111,2222,3333`. You can use this bot to find your Telegram ID - `@jsondumpbot` (result.message.from.id)
- TOKEN - your bot secret token to send notifications through
- CHECK_EVERY_N_SECONDS - send GET HTTP request 
- NOTIFY_FAILED_N_TIMES_IN_ROW - notification will be sent after N errors in a row
- URL - url to monitor `https://www.google.com/`, should be available through GET HTTP request

See docker compose example to see