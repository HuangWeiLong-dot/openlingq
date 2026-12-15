# Captain Haddock

The OpenLingQ community Discord bot, written in Go with [discordgo](https://github.com/bwmarrin/discordgo).

## Run it

```sh
cp .env.example .env   # fill in the token and server ID
set -a; source .env; set +a
go run .
```

On startup it registers its slash commands (`/ping`, `/links`) on the server named by `DISCORD_GUILD_ID`. Add a command in `commands.go`: one entry in `commands` and one in `handlers`.

## Invite it

The bot needs the `bot` and `applications.commands` scopes. Build the invite URL in the Developer Portal under OAuth2 > URL Generator, or use:

```
https://discord.com/oauth2/authorize?client_id=<APPLICATION_ID>&scope=bot+applications.commands&permissions=0
```
