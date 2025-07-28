# SQL目录说明

## 目录结构
```
sql/
├── README.md           # 本说明文件
└── create_tables.sql   # 完整的建表语句
```

## 文件说明

### create_tables.sql
包含所有数据库表的完整建表语句，包括：
- 表结构定义
- 主键和外键约束
- 索引定义（包括优化后的索引）
- 全文索引（使用ngram解析器）

## 表结构概览

### 1. users表
- 用户基本信息
- 包含openid、username、avatar等字段
- 主键：id，唯一索引：openid

### 2. categories表
- 用户分类信息
- 包含name、user_id等字段
- 主键：id，索引：user_id

### 3. notes表
- 笔记内容表
- 包含title、content、user_id、category_id等字段
- 主键：id，外键：category_id
- 多个优化索引：user_id、user_updated、user_category等
- 全文索引：title和content（ngram解析器）

### 4. audio_settings表
- 音频设置表
- 包含note_id、voice_type、speed等字段
- 主键：id，索引：note_id

## 使用方法

### 创建数据库
```sql
CREATE DATABASE ainotes CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
```

### 执行建表语句
```bash
mysql -hlocalhost -P3306 -uroot -p[密码] ainotes < sql/create_tables.sql
```

## 索引优化

所有表都包含了经过优化的索引，以提升查询性能：
- 用户相关查询的索引
- 分类相关查询的索引
- 时间排序的索引
- 全文搜索索引（支持中文）

详细说明请参考：`../README_INDEX_OPTIMIZATION.md` 