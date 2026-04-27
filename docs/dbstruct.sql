-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: localhost
-- Generation Time: Apr 17, 2024 at 05:41 AM
-- Server version: 10.6.16-MariaDB-0ubuntu0.22.04.1-log
-- PHP Version: 8.2.11

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";

--
-- Database: `n186258_fedin`
--

-- --------------------------------------------------------

--
-- Table structure for table `configs`
--

CREATE TABLE `configs` (
  `name` varchar(256) NOT NULL,
  `value` varchar(15120) NOT NULL,
  `ctimems` bigint(20) NOT NULL DEFAULT 0,
  `mtimems` bigint(20) NOT NULL DEFAULT 0,
  `appname` varchar(256) NOT NULL,
  `disabled` int(11) NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `depnodes`
--

CREATE TABLE `depnodes` (
  `id` bigint(20) NOT NULL,
  `nodename` varchar(256) NOT NULL,
  `ctimems` bigint(20) NOT NULL,
  `uptimems` bigint(20) NOT NULL,
  `ctimestr` varchar(256) NOT NULL,
  `uptimestr` varchar(256) NOT NULL,
  `reportip` varchar(256) NOT NULL,
  `nodeversion` varchar(256) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `diskfs`
--

CREATE TABLE `diskfs` (
  `inode` bigint(20) NOT NULL,
  `lft` bigint(20) NOT NULL,
  `rgt` bigint(20) NOT NULL,
  `ctime` bigint(20) NOT NULL DEFAULT 0,
  `mtime` bigint(20) NOT NULL DEFAULT 0,
  `isdir` int(11) NOT NULL DEFAULT 1,
  `name` varchar(256) NOT NULL,
  `value` text DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Nested Set Model';

-- --------------------------------------------------------

--
-- Table structure for table `keyvals`
--

CREATE TABLE `keyvals` (
  `name` varchar(256) NOT NULL,
  `value` text NOT NULL,
  `ctimems` bigint(20) NOT NULL,
  `deleted` int(11) NOT NULL,
  `mtimems` bigint(20) NOT NULL,
  `expirems` bigint(20) NOT NULL,
  `subchan` varchar(256) NOT NULL,
  `maxretry` int(11) NOT NULL DEFAULT 0,
  `nowretry` int(11) NOT NULL DEFAULT 0,
  `succstop` int(11) NOT NULL DEFAULT 1,
  `results` text DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `messages`
--

CREATE TABLE `messages` (
  `id` bigint(20) NOT NULL,
  `feditype` varchar(32) NOT NULL COMMENT 'mmmnixs',
  `fedisite` varchar(256) NOT NULL,
  `matrixid` varchar(256) DEFAULT NULL,
  `misskeyid` varchar(256) DEFAULT NULL,
  `mastodonid` varchar(256) DEFAULT NULL,
  `telegramid` varchar(256) DEFAULT NULL,
  `slackid` varchar(256) DEFAULT NULL,
  `nostrid` varchar(256) DEFAULT NULL,
  `joplinid` varchar(256) DEFAULT NULL,
  `drupalid` varchar(256) DEFAULT NULL,
  `content` text NOT NULL,
  `title` text DEFAULT NULL,
  `digest` text DEFAULT NULL,
  `ctformat` varchar(32) DEFAULT NULL COMMENT 'md,html,txt',
  `deleted` int(11) NOT NULL DEFAULT 0,
  `visible` varchar(32) NOT NULL COMMENT 'priv,folw,home,pub',
  `user` varchar(256) NOT NULL,
  `srcurl` varchar(256) DEFAULT NULL,
  `picurl1` varchar(256) DEFAULT NULL,
  `picurl2` varchar(256) DEFAULT NULL,
  `picurl3` varchar(256) DEFAULT NULL,
  `ctime` bigint(20) NOT NULL,
  `mtime` bigint(20) NOT NULL,
  `tags` varchar(512) DEFAULT NULL,
  `channel` varchar(256) DEFAULT NULL,
  `channame` varchar(256) DEFAULT NULL,
  `reactions` varchar(256) DEFAULT NULL,
  `rawdata` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`rawdata`))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `offdownloads`
--

CREATE TABLE `offdownloads` (
  `id` bigint(20) NOT NULL,
  `url` varchar(256) NOT NULL,
  `canredir` int(11) NOT NULL,
  `cookie` varchar(999) DEFAULT NULL,
  `headers` varchar(999) DEFAULT NULL,
  `ctimems` bigint(20) NOT NULL,
  `mtimems` bigint(20) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `s3store`
--

CREATE TABLE `s3store` (
  `id` bigint(20) NOT NULL,
  `bucket` varchar(256) NOT NULL,
  `prefix` varchar(256) NOT NULL DEFAULT '',
  `path` varchar(256) NOT NULL,
  `ctimems` bigint(20) NOT NULL,
  `mtimems` bigint(20) NOT NULL,
  `content` text DEFAULT NULL,
  `size` bigint(20) NOT NULL DEFAULT 0,
  `deleted` int(11) NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `weblogs`
--

CREATE TABLE `weblogs` (
  `id` bigint(20) NOT NULL,
  `ctime` bigint(20) NOT NULL,
  `stime` varchar(256) NOT NULL,
  `extra` varchar(512) NOT NULL,
  `log` text NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Indexes for dumped tables
--

--
-- Indexes for table `configs`
--
ALTER TABLE `configs`
  ADD PRIMARY KEY (`name`),
  ADD KEY `ctimems` (`ctimems`),
  ADD KEY `appname` (`appname`);

--
-- Indexes for table `depnodes`
--
ALTER TABLE `depnodes`
  ADD PRIMARY KEY (`id`);

--
-- Indexes for table `diskfs`
--
ALTER TABLE `diskfs`
  ADD PRIMARY KEY (`inode`),
  ADD KEY `rgt` (`rgt`),
  ADD KEY `lft` (`lft`) USING BTREE,
  ADD KEY `ctime` (`ctime`),
  ADD KEY `isdir` (`isdir`),
  ADD KEY `name` (`name`),
  ADD KEY `mtime` (`mtime`) USING BTREE;
ALTER TABLE `diskfs` ADD FULLTEXT KEY `name_2` (`name`);

--
-- Indexes for table `keyvals`
--
ALTER TABLE `keyvals`
  ADD PRIMARY KEY (`name`),
  ADD KEY `deleted` (`deleted`),
  ADD KEY `ctimems` (`ctimems`),
  ADD KEY `expirems` (`expirems`),
  ADD KEY `mtimems` (`mtimems`),
  ADD KEY `nowretry` (`nowretry`);
ALTER TABLE `keyvals` ADD FULLTEXT KEY `value` (`value`);

--
-- Indexes for table `messages`
--
ALTER TABLE `messages`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `feditype_2` (`feditype`,`matrixid`),
  ADD UNIQUE KEY `feditype_3` (`feditype`,`slackid`),
  ADD UNIQUE KEY `feditype_4` (`feditype`,`misskeyid`),
  ADD UNIQUE KEY `feditype_5` (`feditype`,`nostrid`),
  ADD UNIQUE KEY `feditype_6` (`feditype`,`mastodonid`),
  ADD UNIQUE KEY `feditype_7` (`feditype`,`telegramid`),
  ADD UNIQUE KEY `feditype_8` (`feditype`,`joplinid`),
  ADD UNIQUE KEY `feditype_9` (`feditype`,`drupalid`),
  ADD KEY `ctime` (`ctime`),
  ADD KEY `mtime` (`mtime`),
  ADD KEY `fedisite` (`fedisite`),
  ADD KEY `mskyid` (`misskeyid`),
  ADD KEY `mtxid` (`matrixid`),
  ADD KEY `slkid` (`slackid`),
  ADD KEY `feditype` (`feditype`),
  ADD KEY `user` (`user`),
  ADD KEY `digest` (`digest`(768)),
  ADD KEY `deleted` (`deleted`),
  ADD KEY `channame` (`channame`);
ALTER TABLE `messages` ADD FULLTEXT KEY `body` (`content`);
ALTER TABLE `messages` ADD FULLTEXT KEY `title` (`title`);

--
-- Indexes for table `offdownloads`
--
ALTER TABLE `offdownloads`
  ADD PRIMARY KEY (`id`);

--
-- Indexes for table `s3store`
--
ALTER TABLE `s3store`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `bucket_2` (`bucket`,`prefix`,`path`),
  ADD KEY `bucket` (`bucket`),
  ADD KEY `prefix` (`prefix`),
  ADD KEY `path` (`path`),
  ADD KEY `ctimems` (`ctimems`),
  ADD KEY `mtimems` (`mtimems`);
ALTER TABLE `s3store` ADD FULLTEXT KEY `content` (`content`);

--
-- Indexes for table `weblogs`
--
ALTER TABLE `weblogs`
  ADD PRIMARY KEY (`id`),
  ADD KEY `ctime` (`ctime`) USING BTREE;
ALTER TABLE `weblogs` ADD FULLTEXT KEY `log` (`log`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `depnodes`
--
ALTER TABLE `depnodes`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `diskfs`
--
ALTER TABLE `diskfs`
  MODIFY `inode` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `messages`
--
ALTER TABLE `messages`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `offdownloads`
--
ALTER TABLE `offdownloads`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `s3store`
--
ALTER TABLE `s3store`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `weblogs`
--
ALTER TABLE `weblogs`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;
COMMIT;
