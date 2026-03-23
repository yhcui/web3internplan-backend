# 当前数据库 Schema - banners 表

**数据库类型**：MySQL  
**最后更新**：2025-03-22  
**重要约束**：  
请严格遵守现有表结构。**禁止**生成任何 ALTER TABLE、CREATE TABLE、DROP TABLE 或其他修改表结构的语句，除非经过我**两次明确确认**。

## banners 表

**表用途**：首页/活动/推广横幅（banner）管理表

| 字段名         | 数据类型          | 允许为空 | 默认值                        | 约束 / 说明                              |
|----------------|-------------------|----------|-------------------------------|------------------------------------------|
| id            | INT               | NO       | AUTO_INCREMENT                | PRIMARY KEY                              |
| tag           | VARCHAR(100)      | NO       | -                             | 横幅分类/标签（如 home、promotion、event） |
| main_title    | VARCHAR(255)      | NO       | -                             | 主标题（必填）                           |
| sub_title     | VARCHAR(255)      | YES      | NULL                          | 副标题（可选）                           |
| button_text   | VARCHAR(50)       | YES      | NULL                          | 按钮文字（可选，如“立即查看”、“了解更多”） |
| banner_image  | VARCHAR(500)      | NO       | -                             | 图片URL或路径（必填）                    |
| status        | ENUM('active','draft') | NO  | 'active'                      | 状态：active（显示）、draft（草稿）      |
| created_at    | TIMESTAMP         | NO       | CURRENT_TIMESTAMP             | 创建时间                                 |
| updated_at    | TIMESTAMP         | NO       | CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 最后更新时间（自动更新） |

### 索引

- `idx_status`：KEY (status)  
  → 用于按状态快速筛选显示/隐藏的横幅
- `idx_created_at`：KEY (created_at DESC)  
  → 用于按创建时间倒序查询（最新横幅优先）

### 外键

- 无外键约束

### 推荐使用注意事项（供 Claude Code 参考）

- 所有新增/修改操作应通过业务代码完成，不建议直接操作数据库
- banner_image 建议存储相对路径或 CDN 完整 URL
- status = 'active' 的记录才在前台展示
- 查询活跃横幅的推荐写法：
  ```sql
  SELECT * FROM banners 
  WHERE status = 'active' 
  ORDER BY created_at DESC;