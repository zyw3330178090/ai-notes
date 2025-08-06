# 数据库迁移指南

本指南将帮助您将本地数据库迁移到阿里云RDS数据库。

## 前提条件

1. 确保已安装MySQL客户端
   ```bash
   # macOS
   brew install mysql-client
   
   # Ubuntu/Debian
   sudo apt-get install mysql-client
   
   # CentOS/RHEL
   sudo yum install mysql
   ```

2. 确保本地MySQL服务正在运行
3. 确保有阿里云RDS数据库的访问权限

## 数据库配置信息

### 本地数据库
- 主机: localhost
- 端口: 3306
- 用户名: root
- 密码: 88888888
- 数据库名: ainotes

### 阿里云RDS数据库
- 主机: summer-camp-dev.rwlb.rds.aliyuncs.com
- 端口: 3306
- 用户名: zhengyewei
- 密码: XvsQ*n%qvvH%k@dg
- 数据库名: zhengyewei

## 迁移步骤

### 1. 测试数据库连接

首先测试阿里云RDS数据库连接：

```bash
cd backend/scripts
./test_connection.sh
```

### 2. 执行数据库迁移

运行迁移脚本：

```bash
cd backend/scripts
./migrate_database.sh
```

迁移脚本将：
- 备份本地数据库
- 创建远程数据库（如果不存在）
- 将数据迁移到远程数据库
- 验证迁移结果
- 清理临时文件

### 3. 更新配置文件

迁移完成后，更新配置文件以使用新的数据库：

```bash
# 备份原配置文件
cp configs/config.yaml configs/config.yaml.backup

# 使用生产环境配置
cp configs/config_prod.yaml configs/config.yaml
```

或者手动修改 `configs/config.yaml` 中的数据库配置：

```yaml
database:
  driver: mysql
  host: summer-camp-dev.rwlb.rds.aliyuncs.com
  port: 3306
  username: zhengyewei
  password: XvsQ*n%qvvH%k@dg
  dbname: zhengyewei
  charset: utf8mb4
  parseTime: true
  loc: Local
  max_idle_conns: 10
  max_open_conns: 100
```

### 4. 初始化表结构（如果需要）

如果远程数据库中没有表结构，可以手动初始化：

```bash
mysql -hsummer-camp-dev.rwlb.rds.aliyuncs.com -P3306 -uzhengyewei -p'XvsQ*n%qvvH%k@dg' zhengyewei < scripts/sql/create_tables.sql
```

## 验证迁移

### 1. 检查数据完整性

```bash
# 检查用户数量
mysql -hsummer-camp-dev.rwlb.rds.aliyuncs.com -P3306 -uzhengyewei -p'XvsQ*n%qvvH%k@dg' -e "SELECT COUNT(*) as user_count FROM zhengyewei.users;"

# 检查笔记数量
mysql -hsummer-camp-dev.rwlb.rds.aliyuncs.com -P3306 -uzhengyewei -p'XvsQ*n%qvvH%k@dg' -e "SELECT COUNT(*) as note_count FROM zhengyewei.notes;"

# 检查分类数量
mysql -hsummer-camp-dev.rwlb.rds.aliyuncs.com -P3306 -uzhengyewei -p'XvsQ*n%qvvH%k@dg' -e "SELECT COUNT(*) as category_count FROM zhengyewei.categories;"
```

### 2. 测试应用连接

启动应用并测试功能是否正常：

```bash
cd backend
go run cmd/main/main.go
```

## 故障排除

### 常见问题

1. **连接被拒绝**
   - 检查网络连接
   - 确认RDS实例状态
   - 检查安全组设置

2. **权限不足**
   - 确认用户名和密码正确
   - 检查用户权限

3. **字符集问题**
   - 确保使用utf8mb4字符集
   - 检查数据编码

4. **数据不一致**
   - 重新运行迁移脚本
   - 手动检查数据

### 日志查看

如果遇到问题，可以查看详细的错误信息：

```bash
# 启用详细日志
mysql -hsummer-camp-dev.rwlb.rds.aliyuncs.com -P3306 -uzhengyewei -p'XvsQ*n%qvvH%k@dg' -v zhengyewei
```

## 回滚方案

如果需要回滚到本地数据库：

1. 恢复原配置文件：
   ```bash
   cp configs/config.yaml.backup configs/config.yaml
   ```

2. 重启应用服务

## 注意事项

1. 迁移前请务必备份重要数据
2. 迁移过程中避免对数据库进行写操作
3. 确保网络连接稳定
4. 建议在低峰期进行迁移
5. 迁移完成后及时更新应用配置 