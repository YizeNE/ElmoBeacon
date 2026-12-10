<p align="center">
  <a href="https://github.com/YizeNE/ElmoBeacon/actions"><img src="https://img.shields.io/github/actions/workflow/status/YizeNE/ElmoBeacon/release.yml?style=flat-square" alt="Build"></a> <a href="https://github.com/YizeNE/ElmoBeacon/releases"><img src="https://img.shields.io/github/v/release/YizeNE/ElmoBeacon?style=flat-square&sort=semver" alt="Release"></a> <a href="https://github.com/YizeNE/ElmoBeacon/releases"><img src="https://img.shields.io/github/downloads/YizeNE/ElmoBeacon/total?style=flat-square" alt="Downloads"></a> <a href="https://github.com/YizeNE/ElmoBeacon"><img src="https://img.shields.io/github/stars/YizeNE/ElmoBeacon?style=flat-square&logo=github&logoColor=white" alt="Stars"></a>
</p>

<p align="center">Languages: <a href="./README.md">简体中文</a> | English</p>

## Preview

![image](preview.png)

## Introduction

<p><a href="https://github.com/YizeNE/ElmoBeacon" rel="nofollow">ElmoBeacon</a> is a tool for storing and analyzing gacha records from <i>Girls' Frontline 2: Exilium</i>. It supports the Dark Winter (China, North America) and the Haoplay (Global, Asia, Japan, Korea).</p>
<p>This is an open-source project maintained by <a href="https://gf2.mcc.wiki" rel="nofollow">MccWiki</a> and the community. If you have any ideas, feel free to submit a PR!</p>

## Requirements

- GF2 client
- Go 1.18+ (dev only)
- Wails v2 CLI (dev only)
- Node.js 18+ (dev only)

## Usage Guide

1. Open this software, click "Sync Records", enter **your own UID** and click "Start Sync" (**⚠ the first sync will ask to install the capture certificate; choose "Yes" — it is installed for the current user only**).
2. When credentials are missing or expired, **click "Start Sync" first**, then keep the game running and **open the gacha record page in the game**. The tool performs built-in HTTPS packet capture automatically and pulls your gacha records from the server. (**⚠ The system proxy is changed temporarily during capture and restored automatically afterwards. If no request is captured for a long time, restart the game and try again.**)
3. Captured credentials are stored per UID in the local database (the `user` table), so **later syncs reuse them without capturing again**. The tool re-captures automatically once the server rejects the credentials (**no manual action needed**). **Sync each account with its own UID; check "Force re-capture credentials" only if sync results stay wrong (e.g. always "no new records"), and make sure the UID matches the account currently logged into the game when capturing.**
4. Once synchronization finishes you can view the statistics (the official server only keeps records for the last six months; sync regularly and keep your local records safe).

## Local Development

1. Clone this repository locally.
2. Run `wails dev` in the project root directory.