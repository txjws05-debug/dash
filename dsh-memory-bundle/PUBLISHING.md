# 发布到 DeepSeek Harness 插件生态

`dsh-memory-bundle` 是第三方 DeepSeek Harness（DSH）插件：一个自包含的
bundle 包（`dsh.bundle` 声明），内置 `node:sqlite` 存储，只 peer 依赖 npm
上已发布的 `@deepseek-ai/cordis` 与 `@deepseek-ai/dsh-tools`。

## 1. 发布到 npm

```sh
npm login                        # 需要你的 npm 账号
pnpm run build                   # 产物进 lib/，随包发布
npm publish                      # npm publish --access public 若包名未占用则无需
```

发布后用户安装：

```sh
dsh plugin --profile <name> add dsh-memory-bundle
```

`files` 已只含 `lib/` + `cordis.patch.yml`；`prepare` 脚本保证 git 安装也会先构建。

## 2. 发布到 GitHub（出现在 dsh-plugin topic 页）

```sh
gh auth login                                     # 你的 token 已失效，先重新登录
gh repo create chun/dsh-memory-bundle --public --source /home/chun/dev/projects/mem/dsh-memory-bundle --push
# 若想保留 mem 仓库本体，把仓库内容换成本目录即可；仓库 landing page 写上描述
```

创建后到仓库页 → 齿轮（About）→ **Topics** 添加：

```
dsh-plugin  deepseek-harness  dsh  ai-agents  memory  cordis
```

加上 topic 后，仓库会自动出现在
https://github.com/topics/dsh-plugin 列表。描述建议：

> Local AI memory for DeepSeek Harness: memory_search / memory_remember /
> memory_context tools over a built-in SQLite store. Install: dsh plugin add
> dsh-memory-bundle

## 3. 进 awesome-dsh-plugin 精选列表（可选，曝光最高）

给 `awesome-dsh-plugin/awesome-dsh-plugin` 仓库发 PR，按它的 README 格式加
一条（名称、描述、安装命令）。同时把 `dsh-plugin` topic 加好，多数精选列表
以此为收录前提。

## 4. 发布前自检（已在本仓库验证过）

```sh
cd dsh-memory-bundle
pnpm install && pnpm run build && pnpm test     # 5 个测试通过

# 真实安装流程（在任意装有 dsh 的机器上）：
dsh plugin --profile demo add /path/to/dsh-memory-bundle
dsh --profile demo --dump-config                # 应看到 "# == dsh-memory-bundle" 层
dsh --profile demo --port 3997                  # 正常启动，无报错
```

## 注意事项

- **版本耦合**：DSH 是 0.1.0-rc 预发布，peer 范围 `^0.1.0-rc.5`。DSH 升级
  到不兼容版本时需重新发布本包。
- **不要依赖 storage 接缝**：npm 上 `@deepseek-ai/dsh-storage*` 停在
  `0.0.1-rc.1`（API 已漂移），所以本包自带 SQLite，不 import 任何 storage 包。
- **包名**：`dsh-memory`（无 scope）已被占用；如需改名，改 package.json 的
  `name` 与 cordis.patch.yml 里的行名即可。
