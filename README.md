<p align="center">
  <img width="100" style="border-radius: 50%" src="https://raw.githubusercontent.com/kn-lim/dreamingway-bot/main/images/dreamingway.png"></img>
  <br>
  <i>I'm a</i> 🤖<i>!</i>
</p>

# dreamingway-bot

![Go](https://img.shields.io/github/go-mod/go-version/kn-lim/dreamingway-bot)
![GitHub Workflow Status - Build](https://img.shields.io/github/actions/workflow/status/kn-lim/dreamingway-bot/build.yaml)
![GitHub Workflow Status - Tests](https://img.shields.io/github/actions/workflow/status/kn-lim/dreamingway-bot/test.yaml?label=tests)
[![codecov](https://codecov.io/gh/kn-lim/dreamingway-bot/branch/main/graph/badge.svg)](https://codecov.io/gh/kn-lim/dreamingway-bot)
![License](https://img.shields.io/github/license/kn-lim/dreamingway-bot)

A personal Discord bot to handle miscellaneous tasks hosted on AWS Lambda.

## Packages Used

- [aws-lambda-go](https://github.com/aws/aws-lambda-go/)
- [aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2)
- [chattingway](https://github.com/kn-lim/chattingway)
- [disgo](https://github.com/disgoorg/disgo)
- [koanf](https://github.com/knadh/koanf)
- [urfave/cli](https://github.com/urfave/cli)
- [zap](https://github.com/uber-go/zap)

# How to Use the Discord Bot

## Discord Slash Commands

| Command | Description |
| - | - |
| `/coinflip` | Flips a coin |
| `/counter` | Manages the counters of the Discord server |
| `/mc` | Manages the Minecraft server |
| `/ping` | Ping command |
| `/pz` | Manages the Project Zomboid server |
| `/roll` | Rolls dice with modifiers |

## Build

Run these commands from the project home directory:

- **Endpoint Function**: `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o binary/bootstrap ./cmd/endpoint/`
- **Task Function**: `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o binary/bootstrap ./cmd/task/`

Then compress each `bootstrap` binary into a separate ZIP file and upload each ZIP file to the related Lambda function.

## Sync Commands with Discord

Each bot has a template in `configs/`, for example `configs/dreamingway.tmpl.yaml`. The template lists the commands that the bot publishes. The private values come from environment variables, where `<BOT>` is the name of the bot in capital letters:

| Name | Description |
| - | - |
| `<BOT>_DISCORD_APP_ID` | Discord Application ID |
| `<BOT>_DISCORD_SERVER_ID_#` | Discord Server ID for server-specific commands |
| `<BOT>_DISCORD_TOKEN` | Discord Bot Token |

To sync from your machine:

1. Set the environment variables of the bot.
2. Generate the config: `mise run config:generate dreamingway`. This creates `configs/dreamingway.yaml`, which Git ignores because it contains the token.
3. Sync the commands: `go run . --config configs/dreamingway.yaml`

On a push to `main`, the build workflow does the same steps for each bot. It reads the values from GitHub Actions secrets with the same names.

```
NAME:
   dreamingway - sync discord commands

USAGE:
   dreamingway [global options]

GLOBAL OPTIONS:
   --verbose, -v               enable verbose logging (default: false)
   --config string, -c string  path to the configuration file (default: "config.yaml")
   --config-string string      configuration as a yaml string
   --dry-run                   show the commands to publish, without any change to discord
   --help, -h                  show help
```

Before you sync a config, run `--dry-run` to see what it will publish. Discord does not change during a dry run. A sync first deletes the current commands of each scope in the config, and a dry run does not show them.

### Running Multiple Bots

One repository can serve several Discord bots. Each bot needs its own config file and its own Discord application.

To add a bot, copy `config.example.yaml` to `configs/<bot>.tmpl.yaml` and add its values. Then add a sync step for the bot to `.github/workflows/build.yaml`.

The endpoint and task binaries are identical for every bot. Bots differ only by their Lambda environment variables and their config file.

## Environment Variables

### Endpoint Lambda Function

| Name | Description |
| - | - |
| `DISCORD_BOT_PUBLIC_KEY` | Discord Bot Public Key |
| `TASK_FUNCTION_NAME` | Name of the Task Lambda Function |

### Task Lambda Function

Lambda sets `AWS_REGION` itself. Each EC2 instance and the counter table must be in the same region as the function.

| Name | Description |
| - | - |
| `CLOUDFLARE_API_TOKEN` | Cloudflare API Token |
| `CLOUDFLARE_ZONE_ID` | Cloudflare Zone ID |
| `COUNTER_DISCORD_ADMIN_ROLE` | Discord Admin Role for `/counter set` and `/counter message` |
| `COUNTER_TABLE_NAME` | Name of the DynamoDB table for the counters |
| `DISCORD_BOT_TOKEN` | Discord Bot Token |
| `MC_ADDRESS` | DNS name that players use to connect to the Minecraft server |
| `MC_CONTAINER_NAME` | Name of the [Docker container](https://github.com/itzg/docker-minecraft-server) of the Minecraft server |
| `MC_DISCORD_ADMIN_ROLE` | Discord Admin Role for the Minecraft server |
| `MC_INSTANCE_ID` | ID of the EC2 instance of the Minecraft server |
| `PZ_ADDRESS` | DNS name that players use to connect to the Project Zomboid server |
| `PZ_CONTAINER_NAME` | Name of the [Docker container](https://github.com/indifferentbroccoli/projectzomboid-server-docker) of the Project Zomboid server |
| `PZ_DISCORD_ADMIN_ROLE` | Discord Admin Role for the Project Zomboid |
| `PZ_INSTANCE_ID` | ID of the EC2 instance of the Project Zomboid server |

## AWS Setup

### Terraform

To create **dreamingway-bot** on AWS, use the [Terraform module](https://github.com/kn-lim/terraform-aws-chattingway/).

### Manual

1. Create the **endpoint** Lambda function on AWS.
    - For the `Runtime`, select `Amazon Linux 2023`.
    - For the `Architecture`, select `arm64`.
2. Add an API Gateway trigger to the **endpoint** Lambda function.
    - Use the following settings:
      - **Intent**: Create a new API
      - **API type**: HTTP API
      - **Security**: Open
3. Create the **task** Lambda function on AWS.
    - For the `Runtime`, select `Amazon Linux 2023`.
    - For the `Architecture`, select `arm64`.
4. Build the **endpoint** and **task** binaries. Name each binary `bootstrap`.
5. Compress each `bootstrap` binary into a separate `bootstrap.zip` file.
6. Upload each ZIP file to the related Lambda function.
7. In the `Configuration` tab, add the required environment variables to each Lambda function.
8. Change the `Timeout` of the **task** Lambda function to 300 seconds. Game server commands can wait up to 4 minutes.
    - Keep the `Timeout` of the **endpoint** Lambda function at 3 seconds. Discord requires a response in 3 seconds.
9. Allow the **endpoint** Lambda function to call `lambda:InvokeFunction` on the **task** Lambda function.
10. If you use game server commands, give the **task** Lambda function these permissions:
    - `ec2:StartInstances` and `ec2:StopInstances` on each EC2 instance.
    - `ssm:SendCommand` on each EC2 instance and on the `AWS-RunShellScript` document.
    - `ec2:DescribeInstances` and `ssm:GetCommandInvocation` on `*`. AWS does not support a smaller scope for them.

### Game Server Instances

Each game server runs in a Docker container on its own EC2 instance. Set up each instance as follows:

- Make sure that the SSM agent runs, and that the role of the instance has the `AmazonSSMManagedInstanceCore` policy.
- Make sure that the container exists. If it does not run, the `start` subcommand starts it.
    - Use the restart policy `always`, so that the server also loads when the instance starts in another way, for example from the AWS console.

## Discord Setup

### Interactions Endpoint URL

1. Find the `API endpoint` value of the API Gateway trigger on the **endpoint** Lambda function.
2. Add this value to the `Interactions Endpoint URL` field of the bot in the [Discord Developer Portal](https://discord.com/developers/).

### OAuth2 Scopes

When you add the bot to a server, use the OAuth2 URL Generator. Give the bot these scopes and permissions:

#### Scopes

- `applications.commands`
- `bot`

#### Bot Permissions

- `Manage Roles`
