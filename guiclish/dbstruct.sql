CREATE TABLE configs (  name text, value text, appname text, dftvalue text DEFAULT "", edited int DEFAULT 0, disabled int, ctimems int, mtimems int, PRIMARY KEY(name) );
insert into configs (name, value, appname, disabled, ctimems, mtimems) values ("theme", "dark", "yti.fedyui", 0, 0, 0);
-- ("user1", "json", "account")

CREATE TABLE messages ( id integer primary key, me text, feditype text, fedisite text, eventid text, roomid text, roomname text, sender text, username text DEFAULT '', content text, msgtype text, msgfmt text, syncbatch text, disabled int default 0, sendty int default 0, ctimems int, mtimems int , tmzone int default 0, picurls text default '');
ALTER TABLE messages add title text default '';
ALTER TABLE messages add tags text default '';

-- 好像不支持中文搜索
-- CREATE VIRTUAL TABLE msgfts USING FTS5(eventid, title, content);

CREATE TABLE rooms (id integer primary key, roomid text, roomname text, roomdesc text DEFAULT "", roomico text DEFAULT "", creator text DEFAULT "", feditype text DEFAULT "", fedisite text DEFAULT "", ctimems int, mtimems int, roomver int default 0);

CREATE TABLE users(ident text primary key, feditype text, fedisite text, name text, icon text, desc text, ctimems int, mtimems int, lastseen int default 0, online int default 0);

-- ???
CREATE TABLE fedis(fedisite text primary key, feditype text, protocol text, name text, icon text, desc text, disabled int, ctimems int, mtimems int);

create index appname_idx on configs(appname);
create unique index name_appname_uniqidx on configs(name, appname);

create index me_idx on messages(me);
create index feditype_idx on messages(feditype);
create index fedisite_idx on messages(fedisite);
create unique index eventid_uniqidx on messages (eventid);
create index roomid_idx on messages(roomid);
create index roomname_idx on messages(roomname);
create index sender_idx on messages(sender);
create index msgtype_idx on messages(msgtype);
create index syncbatch_idx on messages(syncbatch);
create index msgs_sendty_idx on messages(sendty);
create index ctimems_idx on messages(ctimems);
create index mtimems_idx on messages(mtimems);
-- todo fulltext

create unique index roomid_feditype_uniqidx on rooms (roomid, feditype);
create index roomname_idx on rooms (roomname);
create index ctimems_idx on rooms (ctimems);
create index mtimems_idx on rooms (mtimems);
create index creator_idx on rooms (creator);

create index users_ctimems_idx on users (ctimems);
create index users_mtimems_idx on users (mtimems);
-- create unique index users_idtypesite_uniqidx on users(ident, feditype, fedisite);
create index fedis_ctimems_idx on fedis (ctimems);
create index fedis_mtimems_idx on fedis (mtimems);
-- create unique index fedis_typesite_uniqidx on fedis(feditype, fedisite);


-- list value/ property table
CREATE TABLE listvalues (keyid text NOT NULL, value text default '', lvtype int default 0, disabled int default 0, ctimems int default 0, mtimems int default 0, PRIMARY KEY(keyid, lvtype, value) );
-- create unique index listvalues_uniqidx on messages (keyid, value, lvtype);
create index listvalues_keyid_idx on listvalues (keyid);
create index listvalues_lvtype_idx on listvalues (lvtype);
create index listvalues_ctimems_idx on listvalues (ctimems);
create index listvalues_mtimems_idx on listvalues (mtimems);
