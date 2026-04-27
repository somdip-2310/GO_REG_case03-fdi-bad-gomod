-- ph... SQLINES DEMO ***
-- ve... SQLINES DEMO ***
-- SQLINES DEMO *** admin.net/
--
-- Ho... SQLINES DEMO ***
-- SQLINES DEMO *** Apr 17, 2024 at 05:41 AM
-- SQLINES DEMO *** 0.6.16-MariaDB-0ubuntu0.22.04.1-log
-- PH... SQLINES DEMO ***

/* SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO"; */
START TRANSACTION;

--
-- SQLINES DEMO *** 8_fedin`
--

-- SQLINES DEMO *** ---------------------------------------

--
-- SQLINES DEMO *** or table `configs`
--

-- SQLINES LICENSE FOR EVALUATION USE ONLY
CREATE TABLE configs (
  name varchar(256) NOT NULL,
  value varchar(15120) NOT NULL,
  ctimems bigint NOT NULL DEFAULT 0,
  mtimems bigint NOT NULL DEFAULT 0,
  appname varchar(256) NOT NULL,
  disabled int NOT NULL DEFAULT 0
) ;

-- SQLINES DEMO *** ---------------------------------------

--
-- SQLINES DEMO *** or table `depnodes`
--

-- SQLINES LICENSE FOR EVALUATION USE ONLY
CREATE TABLE depnodes (
  id bigint NOT NULL,
  nodename varchar(256) NOT NULL,
  ctimems bigint NOT NULL,
  uptimems bigint NOT NULL,
  ctimestr varchar(256) NOT NULL,
  uptimestr varchar(256) NOT NULL,
  reportip varchar(256) NOT NULL,
  nodeversion varchar(256) DEFAULT NULL
) ;

-- SQLINES DEMO *** ---------------------------------------

--
-- SQLINES DEMO *** or table `diskfs`
--

-- SQLINES LICENSE FOR EVALUATION USE ONLY
CREATE TABLE diskfs (
  inode bigint NOT NULL,
  lft bigint NOT NULL,
  rgt bigint NOT NULL,
  ctime bigint NOT NULL DEFAULT 0,
  mtime bigint NOT NULL DEFAULT 0,
  isdir int NOT NULL DEFAULT 1,
  namep varchar(256) NOT NULL,
  valuep text DEFAULT NULL
)  ;

-- SQLINES DEMO *** ---------------------------------------

--
-- SQLINES DEMO *** or table `keyvals`
--

-- SQLINES LICENSE FOR EVALUATION USE ONLY
CREATE TABLE keyvals (
  name varchar(256) NOT NULL,
  value text NOT NULL,
  ctimems bigint NOT NULL,
  deleted int NOT NULL,
  mtimems bigint NOT NULL,
  expirems bigint NOT NULL,
  subchan varchar(256) NOT NULL,
  maxretry int NOT NULL DEFAULT 0,
  nowretry int NOT NULL DEFAULT 0,
  succstop int NOT NULL DEFAULT 1,
  results text DEFAULT NULL
) ;

-- SQLINES DEMO *** ---------------------------------------

--
-- SQLINES DEMO *** or table `offdownloads`
--

-- SQLINES LICENSE FOR EVALUATION USE ONLY
CREATE TABLE offdownloads (
  id bigint NOT NULL,
  url varchar(256) NOT NULL,
  canredir int NOT NULL,
  cookie varchar(999) DEFAULT NULL,
  headers varchar(999) DEFAULT NULL,
  ctimems bigint NOT NULL,
  mtimems bigint NOT NULL
) ;

-- SQLINES DEMO *** ---------------------------------------

-- s3store definition

-- Drop table

-- DROP TABLE public.s3store;

CREATE TABLE s3store (
	id int8 DEFAULT unique_rowid() NOT NULL,
	bucket varchar(256) NOT NULL,
	prefix varchar(256) DEFAULT ''::STRING NOT NULL,
	"path" varchar(256) NOT NULL,
	ctimems int8 NOT NULL,
	mtimems int8 NOT NULL,
	content text NULL,
	"size" int8 DEFAULT 0 NOT NULL,
	deleted int8 DEFAULT 0 NOT NULL,
    md5val text DEFAULT ""::STRING NOT NULL,
    sha1val text DEFAULT ""::STRING NOT NULL,
    sha256val text DEFAULT ""::STRING NOT NULL,
	rowid int8 DEFAULT unique_rowid() NOT NULL,
	CONSTRAINT s3store_pkey PRIMARY KEY (rowid ASC),
	CONSTRAINT s3store_unique UNIQUE (bucket ASC, prefix ASC, path ASC)
);

-- SQLINES DEMO *** ---------------------------------------

-- public.weblogs definition

-- Drop table

-- DROP TABLE public.weblogs;

CREATE TABLE weblogs (
	id int8 DEFAULT unique_rowid() NOT NULL,
	ctime int8 NOT NULL,
	stime varchar(256) NOT NULL,
	extra varchar(512) NOT NULL,
	log text NOT NULL,
	rowid int8 DEFAULT unique_rowid() NOT NULL,
	CONSTRAINT weblogs_pkey PRIMARY KEY (rowid ASC)
);
CREATE INDEX weblogs_ctime_idx ON public.weblogs (ctime);

--
-- SQLINES DEMO *** d tables
--

--
-- SQLINES DEMO ***  `configs`
--
ALTER TABLE configs
  ADD PRIMARY KEY (name),
  ADD KEY ctimems (ctimems),
  ADD KEY appname (appname);

--
-- SQLINES DEMO ***  `depnodes`
--
ALTER TABLE depnodes
  ADD PRIMARY KEY (id);

--
-- SQLINES DEMO ***  `diskfs`
--
ALTER TABLE diskfs
  ADD PRIMARY KEY (inode),
  ADD KEY rgt (rgt),
  ADD KEY lft (lft) USING BTREE,
  ADD KEY ctime (ctime),
  ADD KEY isdir (isdir),
  ADD KEY name (name),
  ADD KEY mtime (mtime) USING BTREE;
ALTER TABLE diskfs ADD FULLTEXT KEY `name_2` (`name`) */;


-- public.keyvals definition

-- Drop table

-- DROP TABLE public.keyvals;

CREATE TABLE keyvals (
	"name" varchar(256) NOT NULL,
	value text NOT NULL,
	ctimems int8 DEFAULT 0 NOT NULL,
	deleted int8 DEFAULT 0 NOT NULL,
	mtimems int8 DEFAULT 0 NOT NULL,
	expirems int8 DEFAULT 0 NOT NULL,
	subchan varchar(256) NOT NULL,
	maxretry int8 DEFAULT 0 NOT NULL,
	nowretry int8 DEFAULT 0 NOT NULL,
	succstop int8 DEFAULT 1 NOT NULL,
	results text NULL,
	rowid int8 DEFAULT unique_rowid() NOT NULL,
	CONSTRAINT keyvals_pkey PRIMARY KEY (rowid ASC),
	CONSTRAINT keyvals_unique UNIQUE (name ASC, subchan ASC)
);

--
-- SQLINES DEMO ***  `messages`
--
-- public.messages definition

-- Drop table

-- DROP TABLE public.messages;

CREATE TABLE public.messages (
	id int8 DEFAULT unique_rowid() NOT NULL,
	feditype varchar(32) NOT NULL,
	fedisite varchar(256) NOT NULL,
	matrixid varchar(256) NULL,
	misskeyid varchar(256) NULL,
	mastodonid varchar(256) NULL,
	telegramid varchar(256) NULL,
	slackid varchar(256) NULL,
	nostrid varchar(256) NULL,
	joplinid varchar(256) NULL,
	drupalid varchar(256) NULL,
	content text NOT NULL,
	title text NULL,
	digest text NULL,
	ctformat varchar(32) NULL,
	deleted int8 DEFAULT 0 NOT NULL,
	"visible" varchar(32) NOT NULL,
	userident varchar(256) NOT NULL,
	srcurl varchar(256) NULL,
	picurl1 varchar(256) NULL,
	picurl2 varchar(256) NULL,
	picurl3 varchar(256) NULL,
	ctime int8 NOT NULL,
	mtime int8 NOT NULL,
	tags varchar(512) NULL,
	channel varchar(256) NULL,
	channame varchar(256) NULL,
	reactions varchar(256) NULL,
	rawdata text NULL,
	rowid int8 DEFAULT unique_rowid() NOT NULL,
	CONSTRAINT check_rawdata CHECK ((json_valid(rawdata))),
	CONSTRAINT messages_pkey PRIMARY KEY (rowid ASC),
	CONSTRAINT messages_unique UNIQUE (feditype ASC, matrixid ASC),
	CONSTRAINT messages_unique_1 UNIQUE (feditype ASC, misskeyid ASC),
	CONSTRAINT messages_unique_2 UNIQUE (feditype ASC, mastodonid ASC),
	CONSTRAINT messages_unique_3 UNIQUE (feditype ASC, telegramid ASC),
	CONSTRAINT messages_unique_4 UNIQUE (feditype ASC, slackid ASC),
	CONSTRAINT messages_unique_5 UNIQUE (feditype ASC, nostrid ASC),
	CONSTRAINT messages_unique_6 UNIQUE (feditype ASC, drupalid ASC),
	CONSTRAINT messages_unique_7 UNIQUE (feditype ASC, joplinid ASC)
);

--
-- SQLINES DEMO ***  `offdownloads`
--
ALTER TABLE offdownloads
  ADD PRIMARY KEY (id);

--
-- SQLINES DEMO ***  `s3store`
--
ALTER TABLE s3store
  ADD PRIMARY KEY (id),
  ADD UNIQUE KEY bucket_2 (bucket,prefix,path),
  ADD KEY bucket (bucket),
  ADD KEY prefix (prefix),
  ADD KEY path (path),
  ADD KEY ctimems (ctimems),
  ADD KEY mtimems (mtimems);
ALTER TABLE s3store ADD FULLTEXT KEY `content` (`content`) */;

--
-- SQLINES DEMO ***  `weblogs`
--
ALTER TABLE weblogs
  ADD PRIMARY KEY (id),
  ADD KEY ctime (ctime) USING BTREE;
ALTER TABLE weblogs ADD FULLTEXT KEY `log` (`log`) */;

--
-- SQLINES DEMO *** r dumped tables
--

--
-- SQLINES DEMO *** r table `depnodes`
--
ALTER TABLE depnodes
  MODIFY id bigint(20) NOT NULL AUTO_INCREMENT;

--
-- SQLINES DEMO *** r table `diskfs`
--
ALTER TABLE diskfs
  MODIFY inode bigint(20) NOT NULL AUTO_INCREMENT;

--
-- SQLINES DEMO *** r table `messages`
--
ALTER TABLE messages
  MODIFY id bigint(20) NOT NULL AUTO_INCREMENT;

--
-- SQLINES DEMO *** r table `offdownloads`
--
ALTER TABLE offdownloads
  MODIFY id bigint(20) NOT NULL AUTO_INCREMENT;

--
-- SQLINES DEMO *** r table `s3store`
--
ALTER TABLE s3store
  MODIFY id bigint(20) NOT NULL AUTO_INCREMENT;

--
-- SQLINES DEMO *** r table `weblogs`
--
ALTER TABLE weblogs
  MODIFY id bigint(20) NOT NULL AUTO_INCREMENT;
COMMIT;
