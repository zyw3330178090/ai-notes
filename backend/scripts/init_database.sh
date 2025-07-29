#!/bin/bash

# 数据库初始化脚本
# 用于创建数据库和执行建表语句

echo "开始初始化数据库..."

# 获取脚本所在目录的绝对路径
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SQL_DIR="$SCRIPT_DIR/../sql"

# 读取配置文件中的数据库信息
DB_HOST="localhost"
DB_PORT="3306"
DB_NAME="ainotes"
DB_USER="root"
DB_PASSWORD=""

# 检查是否提供了密码参数
if [ $# -eq 1 ]; then
    DB_PASSWORD=$1
fi

# 构建MySQL连接字符串
if [ -z "$DB_PASSWORD" ]; then
    MYSQL_CMD="mysql -h$DB_HOST -P$DB_PORT -u$DB_USER"
else
    MYSQL_CMD="mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD"
fi

echo "创建数据库..."
$MYSQL_CMD -e "CREATE DATABASE IF NOT EXISTS $DB_NAME CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"

if [ $? -ne 0 ]; then
    echo "❌ 数据库创建失败！"
    exit 1
fi

echo "执行建表语句..."
if [ -z "$DB_PASSWORD" ]; then
    MYSQL_CMD="mysql -h$DB_HOST -P$DB_PORT -u$DB_USER $DB_NAME"
else
    MYSQL_CMD="mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME"
fi

$MYSQL_CMD < "$SQL_DIR/create_tables.sql"

if [ $? -eq 0 ]; then
    echo "✅ 数据库初始化成功！"
    echo "✅ 数据库：$DB_NAME"
    echo "✅ 表结构：users, categories, notes, audio_settings"
    echo "✅ 索引：已优化，包含全文索引（ngram解析器）"
else
    echo "❌ 数据库初始化失败！"
    exit 1
fi 