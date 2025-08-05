# 数据库迁移脚本说明

## 概述

本目录包含数据库迁移脚本，用于更新数据库表结构以支持新功能。

## 迁移脚本

### 1. create_tables.sql
- **用途**：创建所有数据库表
- **执行时机**：首次部署时
- **说明**：包含完整的表结构定义，包括播客相关字段



## 执行方法

### 方法一：使用MySQL命令行

```bash
# 连接到数据库
mysql -h localhost -u username -p database_name


```

### 方法二：使用脚本执行

```bash
# 进入scripts目录
cd backend/scripts

# 执行数据库初始化脚本
./init_database.sh
```





## 注意事项

1. **备份数据**：执行迁移前请备份现有数据
2. **权限检查**：确保数据库用户有ALTER TABLE权限
3. **版本兼容**：确保MySQL版本支持新增的字段类型
4. **索引优化**：新增字段会自动创建索引以优化查询性能



## 验证迁移

执行迁移后，可以通过以下SQL验证表结构是否正确创建：

```sql
-- 查看所有表
SHOW TABLES;

-- 查看notes表结构
DESCRIBE notes;
``` 