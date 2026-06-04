# Yapper Mattermost
This is a wrapper around [yapper](https://github.com/AleksaSvitlica/yapper), which can post the generated pairings to a [Mattermost](https://mattermost.com/) channel.

This relies on the IDs in the yapper config being Mattermost IDs.

# Configuration

Two config files are necessary to use yapper-mattermost.

## Yapper config
See the [yapper](https://github.com/AleksaSvitlica/yapper#configuration-file) documentation for the format. This defines the participants and their pairing rules.

## Mattermost config
This defines where to post the pairing messages and what bot to use.

```json
{
  "channel_name": "",
  "server_url": "",
  "token": "",
  "team_name": "",
  "bot_username": ""
}
```

During initial setup it might be helpful to send direct messages to yourself to confirm it all works:
```json
{
  "channel_name": "your-username",
  "server_url": "",
  "token": "",
  "bot_username": "",
  "channel_type": "direct"
}

```

# Usage

```sh
go run ./cmd/yapper-mattermost/ \
     -yapper-config yapper-config.json \
     -mattermost-config mm-config.json
```
