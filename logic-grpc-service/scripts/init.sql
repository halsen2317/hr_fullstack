-- ============================================================
-- 招聘系统数据库初始化脚本
-- 使用方法: mysql -u root -p < scripts/init.sql
-- ============================================================

CREATE DATABASE IF NOT EXISTS recruitment
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_general_ci;

USE recruitment;

-- ----------------------------
-- 1. 用户表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `users` (
  `id`         BIGINT       NOT NULL AUTO_INCREMENT,
  `username`   VARCHAR(64)  NOT NULL COMMENT '用户名',
  `password`   VARCHAR(256) NOT NULL COMMENT '密码(bcrypt)',
  `role`       TINYINT      NOT NULL DEFAULT 0 COMMENT '角色: 1=HR, 2=候选人',
  `created_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- ----------------------------
-- 2. 候选人档案表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `candidate_profiles` (
  `id`                 BIGINT       NOT NULL AUTO_INCREMENT,
  `user_id`            BIGINT       NOT NULL COMMENT '关联users.id',
  `real_name`          VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '真实姓名',
  `phone`              VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '联系电话',
  `education`          VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '最高学历',
  `university`         VARCHAR(128) NOT NULL DEFAULT '' COMMENT '毕业院校',
  `experience`         TEXT         COMMENT '工作经历',
  `project_experience` TEXT         COMMENT '项目经历',
  `skills`             TEXT         COMMENT '核心技能标签',
  `created_at`         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='候选人结构化档案表';

-- ----------------------------
-- 3. 岗位表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `jobs` (
  `id`          BIGINT       NOT NULL AUTO_INCREMENT,
  `hr_id`       BIGINT       NOT NULL COMMENT '发布HR的用户ID',
  `title`       VARCHAR(128) NOT NULL COMMENT '岗位标题',
  `description` TEXT         COMMENT '岗位描述',
  `status`      TINYINT      NOT NULL DEFAULT 1 COMMENT '状态: 1=上架, 2=下架',
  `created_at`  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_hr_id` (`hr_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='招聘岗位表';

-- ----------------------------
-- 4. 简历表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `resumes` (
  `id`         BIGINT       NOT NULL AUTO_INCREMENT,
  `user_id`    BIGINT       NOT NULL COMMENT '关联users.id',
  `oss_key`    VARCHAR(256) NOT NULL COMMENT 'OSS存储路径',
  `file_name`  VARCHAR(256) NOT NULL COMMENT '原始文件名',
  `file_size`  BIGINT       NOT NULL DEFAULT 0 COMMENT '文件大小(字节)',
  `created_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='简历OSS记录表';

-- ----------------------------
-- 5. 岗位投递表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `job_applications` (
  `id`           BIGINT   NOT NULL AUTO_INCREMENT,
  `job_id`       BIGINT   NOT NULL COMMENT '关联jobs.id',
  `candidate_id` BIGINT   NOT NULL COMMENT '关联users.id(候选人)',
  `status`       TINYINT  NOT NULL DEFAULT 1 COMMENT '状态: 1=已投递',
  `created_at`   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_job_id` (`job_id`),
  KEY `idx_candidate_id` (`candidate_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='岗位投递记录表';

-- ----------------------------
-- 6. AI对话记录表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `ai_chat_records` (
  `id`         BIGINT       NOT NULL AUTO_INCREMENT,
  `hr_id`      BIGINT       NOT NULL COMMENT '关联users.id(HR)',
  `role`       VARCHAR(16)  NOT NULL COMMENT '角色: user=提问, assistant=AI回复',
  `content`    TEXT         NOT NULL COMMENT '对话内容',
  `created_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_hr_id` (`hr_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI对话历史记录表';
