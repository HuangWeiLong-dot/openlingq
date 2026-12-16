# Captain Haddock

The OpenLingQ community Discord bot, written in Go with [discordgo](https://github.com/bwmarrin/discordgo).

## Run it

```sh
cp .env.example .env   # fill in the token and server ID
set -a; source .env; set +a
go run .
```

It greets each newcomer in `DISCORD_WELCOME_CHANNEL_ID` (or the server's system channel), pointing them at the app and the useful channels. That needs **Server Members Intent**, turned on under Bot in the Developer Portal.

On startup it registers its slash commands (`/ping`, `/links`) on the server named by `DISCORD_GUILD_ID`. Add a command in `commands.go`: one entry in `commands` and one in `handlers`.

## Invite it

The bot needs the `bot` and `applications.commands` scopes. Build the invite URL in the Developer Portal under OAuth2 > URL Generator, or use:

```
https://discord.com/oauth2/authorize?client_id=<APPLICATION_ID>&scope=bot+applications.commands&permissions=0
```

## Deploy it

```sh
docker compose up -d --build   # reads .env
```
