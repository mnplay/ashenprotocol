# Q&A

## 菜单/工具配置修改后不生效

**Q: 在 `manifest.ash` 中新增了工具配置，重新编译后网页左侧菜单看不到新入口，为什么？**

**A:** 配置文件（`manifest.ash`）在 Web 服务启动时加载一次，之后缓存在内存中。**重编译不会重启服务**，因此配置文件改动对运行中的服务无效。

**Q: 如何让新配置生效？**

**A:** 必须手动重启 Web 服务：

```bash
# 停止当前服务
pkill -f "Ashen-Protocol"

# 重新启动
./dist/Ashen-Protocol
# 或开发模式
make dev
```

**Q: 当前架构是否支持热加载（修改配置不重启）？**

**A:** 不支持。当前 `main.go` 中 `config.Load()` 只在 `NewApp()` 时调用一次，配置缓存于内存。若需要热加载能力，可引入 `fsnotify` 实现文件监听，但这并非当前项目特性。

## AI技能管理

### 如何添加新技能？

**Q: 如何添加一个新的AI技能？**

**A:** 按以下步骤操作：

1. **创建技能目录结构**

```bash
mkdir -p modules/skills/<skill-name>/scripts
```

2. **创建必需文件**（三个文件缺一不可）
   - `SKILL.md` - LLM上下文说明，描述技能用途和触发条件
   - `skill.json` - 技能元数据（name、description、entry、runtime、params）
   - `scripts/main.py` - 执行脚本（或其他语言）

3. **重启服务使技能生效**

```bash
# 停止当前服务
pkill -f "Ashen-Protocol"

# 重新启动
./dist/Ashen-Protocol
# 或开发模式
make dev
```

4. **验证技能加载**

```bash
curl http://localhost:6622/api/ai/skills \
  -H "Authorization: Bearer <API_KEY>"
```

### 如何删除技能？

**Q: 如何删除一个已有的AI技能？**

**A:** 操作步骤：

1. **删除技能目录**

```bash
rm -rf modules/skills/<skill-name>
```

2. **更新相关文档**（如有引用）
   - `docs/requirements/ai-skill-usage-guide.md` - 已实现技能列表
   - 其他文档中的示例代码

3. **重启服务**

```bash
pkill -f "Ashen-Protocol"
./dist/Ashen-Protocol
```

**注意：** 技能加载在服务启动时完成，删除目录后必须重启才能生效。运行中的服务不会自动检测技能目录变化。
