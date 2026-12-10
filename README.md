<p align="center">
  <a href="https://github.com/YizeNE/ElmoBeacon/actions"><img src="https://img.shields.io/github/actions/workflow/status/YizeNE/ElmoBeacon/release.yml?style=flat-square" alt="Build"></a> <a href="https://github.com/YizeNE/ElmoBeacon/releases"><img src="https://img.shields.io/github/v/release/YizeNE/ElmoBeacon?style=flat-square&sort=semver" alt="Release"></a> <a href="https://github.com/YizeNE/ElmoBeacon/releases"><img src="https://img.shields.io/github/downloads/YizeNE/ElmoBeacon/total?style=flat-square" alt="Downloads"></a> <a href="https://github.com/YizeNE/ElmoBeacon"><img src="https://img.shields.io/github/stars/YizeNE/ElmoBeacon?style=flat-square&logo=github&logoColor=white" alt="Stars"></a>
</p>

<p align="center">Languages: 简体中文 | <a href="./README.en.md">English</a></p>

## 图片预览

![image](preview.png)

## 项目介绍

<p><a href="https://github.com/YizeNE/ElmoBeacon" rel="nofollow">ElmoBeacon</a> 是一款用以存储和分析《少女前线2：追放》抽卡记录的工具，兼容暗冬服务器（中国大陆、北美）和好玩服务器（全球、亚洲、日本、韩国）。</p>
<p>这是一个开源项目，由<a href="https://gf2.mcc.wiki" rel="nofollow">MccWiki</a> 和社区共同维护。如果您对该项目有任何想法，欢迎提交PR！</p>

## 运行需求

- 少前2客户端
- Go 1.18+ （仅开发）
- Wails v2 CLI（仅开发）
- Node.js 18+（仅开发）

## 使用教程

1. 打开本软件，点击同步记录后输入**自己的UID**并点击「开始同步」（**⚠首次同步会弹窗请求安装抓包证书，选择「是」即可，证书仅安装到当前用户**）
1. 凭证缺失或失效时需要抓包：**先点击「开始同步」，再保持游戏运行并在游戏内打开抽卡记录页面**，软件会自动完成HTTPS抓包并从服务器拉取抽卡记录（**⚠抓包期间会临时修改系统代理，同步结束后自动恢复；若长时间未捕获到请求，请重启游戏后重试**）
1. 抓到的凭证按 UID 保存在本地数据库（`user` 表），**之后同步直接使用，无需重复抓包**；凭证失效时会自动重新抓包（**无需手动操作**）。**每个账号用各自的 UID 分别同步即可、互不影响；若同步结果长期异常（如一直无新增），可勾选「强制重新抓取凭证」刷新凭证。抓包时请确保 UID 填写的是游戏当前登录的账号**
1. 同步完成后即可查看统计分析（官方服务器仅保存近六个月内的记录，请定期同步并妥善保存本地记录）

## 本地开发

1. 克隆本项目到本地
2. 在项目根目录运行`wails dev`命令
