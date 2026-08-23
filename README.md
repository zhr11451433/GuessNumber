https://roadmap.sh/projects/number-guessing-game
🎮 基于 Go 开发的猜数字小游戏，同时支持 **CLI 命令行模式** 和 **Web 网页模式**，为 roadmap.sh 后端练手项目。
## 项目介绍

电脑随机生成 1‑100 的目标数字，玩家选择难度开始游戏，通过不断输入猜测数字，根据「偏大 / 偏小」提示推理出正确数字。

- 三种难度，对应不同可猜测次数
- 计时器统计本局耗时
- 持久化保存各难度最高分（JSON 文件存储）
- 支持重复游玩，提供网页前端交互界面

适合用来练习：Go HTTP 服务、JSON 序列化反序列化、文件 IO、简单前后端交互。
## 功能特性

- ✅ 简单 / 中等 / 困难 三种难度，不同猜测次数上限
- ✅ 游戏计时，统计本局用时
- ✅ 最高分持久化到 `highscore.json`，重启服务数据不丢失
- ✅ Web 网页可视化操作，浏览器直接游玩
- ✅ 命令行 CLI 原生游玩模式
- ✅ 大小提示，游戏结束支持重新开始
## 快速运行

### 环境要求

Go 1.21+

### 1. 克隆仓库

```
git clone https://github.com/zhr11451433/guessnumber.git
cd guessnumber
```

### 2. 直接启动服务

```
go run main.go
```

### 3. 开始游戏

启动成功后，浏览器访问：

```
http://localhost:8080
```

打开网页即可游玩。

> 
> 程序会自动生成 `highscore.json` 文件，用来记录游戏最高分。
## 项目结构

```
guessnumber/
├── go.mod
├── go.sum
├── main.go          # Go后端主逻辑，HTTP服务、游戏业务、文件读写
├── index.html       # Web前端页面
└── highscore.json   # 自动生成，存储各难度最高分
```

## 技术栈

- **后端**：Go 标准库（net/http、encoding/json、time、math/rand）
- **前端**：原生 HTML + JavaScript，无第三方框架
- **存储**：本地 JSON 文件持久化
- ## 来源

roadmap.sh backend 练习项目 number‑guessing‑game，在原始 CLI 需求基础上扩展 Web 网页版本。
