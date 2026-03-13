# Redis Commands Cheat Sheet - বিস্তারিত বাংলা সহ উদাহরণ

এই README তে Redis এর সকল গুরুত্বপূর্ণ কমান্ড, ব্যবহারক্ষেত্র এবং উদাহরণ দেখানো হয়েছে। Go backend, caching, এবং general Redis ব্যবহারের জন্য উপযুক্ত।

---

## ১. কী কমান্ড (Key Commands)

| কমান্ড             | উদ্দেশ্য              | উদাহরণ                    | ব্যবহারক্ষেত্র                       |
| ------------------ | --------------------- | ------------------------- | ------------------------------------ |
| DEL key            | Key মুছে ফেলা         | `DEL user:1`              | আপডেটের পর cached data remove করা    |
| EXISTS key         | Key আছে কি না চেক     | `EXISTS user:1` → 1/0     | DB fetch করার আগে cache validate করা |
| EXPIRE key seconds | Key এর expiry set করা | `EXPIRE user:1 3600`      | ১ ঘণ্টার পরে cache auto delete করা   |
| TTL key            | Key এর বাকি TTL দেখা  | `TTL user:1` → seconds    | Cache expiry monitor করা             |
| KEYS pattern       | Key তালিকা বের করা    | `KEYS user:*`             | Debug বা key search করা              |
| RENAME key newkey  | Key rename করা        | `RENAME user:1 user:1001` | Key restructure করা                  |

## ২. স্ট্রিং কমান্ড (String Commands)

| কমান্ড                   | উদ্দেশ্য                | উদাহরণ                                 | ব্যবহারক্ষেত্র            |
| ------------------------ | ----------------------- | -------------------------------------- | ------------------------- |
| SET key value            | Value সেট করা           | `SET user:1 '{"name":"Nahid"}'`        | API response cache করা    |
| GET key                  | Value পাওয়া             | `GET user:1` → `{"name":"Nahid"}`      | Cached data পড়া           |
| SETEX key seconds value  | Value + expiry set করা  | `SETEX user:1 3600 '{"name":"Nahid"}'` | Auto-expiring cache       |
| MSET key1 val1 key2 val2 | একসাথে multiple set     | `MSET user:1 '{...}' user:2 '{...}'`   | Batch cache insert        |
| MGET key1 key2           | একসাথে multiple get     | `MGET user:1 user:2`                   | Batch read cached data    |
| INCR key                 | Integer value increment | `INCR page_views`                      | Page view count track করা |
| DECR key                 | Integer value decrement | `DECR page_views`                      | Counter কমানো             |

## ৩. হ্যাশ কমান্ড (Hash Commands)

| কমান্ড                      | উদ্দেশ্য            | উদাহরণ                                  | ব্যবহারক্ষেত্র                   |
| --------------------------- | ------------------- | --------------------------------------- | -------------------------------- |
| HSET key field value        | Hash field set করা  | `HSET user:1 name "Nahid"`              | User profile structure cache করা |
| HGET key field              | Hash field read করা | `HGET user:1 name` → `Nahid`            | নির্দিষ্ট field fetch করা        |
| HGETALL key                 | সব fields read করা  | `HGETALL user:1` → `name:Nahid, age:21` | Full object fetch করা            |
| HDEL key field              | Field মুছে ফেলা     | `HDEL user:1 name`                      | Attribute remove করা             |
| HEXISTS key field           | Field আছে কি না চেক | `HEXISTS user:1 name` → 1/0             | Update আগে validate করা          |
| HINCRBY key field increment | Field increment     | `HINCRBY user:1 age 1`                  | Numeric field update করা         |

## ৪. লিস্ট কমান্ড (List Commands)

| কমান্ড                | উদ্দেশ্য          | উদাহরণ                  | ব্যবহারক্ষেত্র           |
| --------------------- | ----------------- | ----------------------- | ------------------------ |
| LPUSH key value       | Left push করা     | `LPUSH tasks "Task 1"`  | High-priority task queue |
| RPUSH key value       | Right push করা    | `RPUSH tasks "Task 2"`  | Normal task queue        |
| LPOP key              | Left থেকে remove  | `LPOP tasks` → `Task 1` | Task process করা         |
| RPOP key              | Right থেকে remove | `RPOP tasks` → `Task 2` | শেষ task remove করা      |
| LRANGE key start stop | Range read করা    | `LRANGE tasks 0 -1`     | সব task fetch করা        |

## ৫. সেট কমান্ড (Set Commands)

| কমান্ড              | উদ্দেশ্য               | উদাহরণ                           | ব্যবহারক্ষেত্র            |
| ------------------- | ---------------------- | -------------------------------- | ------------------------- |
| SADD key value      | Set এ add করা          | `SADD tags "flutter"`            | Unique tags cache করা     |
| SREM key value      | Set থেকে remove করা    | `SREM tags "flutter"`            | অপ্রয়োজনীয় tag remove করা |
| SMEMBERS key        | সব member read করা     | `SMEMBERS tags` → `flutter, go`  | UI তে tag list দেখানো     |
| SISMEMBER key value | Member আছে কি না check | `SISMEMBER tags "flutter"` → 1/0 | Tag validate করা          |

## ৬. Sorted Set Commands

| কমান্ড                             | উদ্দেশ্য          | উদাহরণ                               | ব্যবহারক্ষেত্র          |
| ---------------------------------- | ----------------- | ------------------------------------ | ----------------------- |
| ZADD key score value               | Score + value add | `ZADD leaderboard 100 "user:1"`      | Leaderboard / ranking   |
| ZRANGE key start stop [WITHSCORES] | Range read        | `ZRANGE leaderboard 0 -1 WITHSCORES` | Top players fetch করা   |
| ZREM key value                     | Value remove করা  | `ZREM leaderboard "user:1"`          | পুরানো entry remove করা |

## ৭. Pub/Sub Commands

| কমান্ড                  | উদ্দেশ্য        | উদাহরণ                   | ব্যবহারক্ষেত্র            |
| ----------------------- | --------------- | ------------------------ | ------------------------- |
| PUBLISH channel message | Message পাঠানো  | `PUBLISH news "Update!"` | Notification broadcast    |
| SUBSCRIBE channel       | Subscribe করা   | `SUBSCRIBE news`         | Real-time message receive |
| UNSUBSCRIBE channel     | Unsubscribe করা | `UNSUBSCRIBE news`       | Notification stop করা     |

## ৮. Transaction / Pipeline Commands

| কমান্ড    | উদ্দেশ্য                    | উদাহরণ          | ব্যবহারক্ষেত্র                 |
| --------- | --------------------------- | --------------- | ------------------------------ |
| MULTI     | Transaction start করা       | `MULTI`         | Batch command execution        |
| EXEC      | Queued commands execute করা | `EXEC`          | সব commands atomically run করা |
| DISCARD   | Transaction cancel করা      | `DISCARD`       | Queued commands abort করা      |
| WATCH key | Key monitor করা             | `WATCH counter` | Transaction আগে key check করা  |

## ৯. Utility / Server Commands

| কমান্ড   | উদ্দেশ্য           | উদাহরণ          | ব্যবহারক্ষেত্র              |
| -------- | ------------------ | --------------- | --------------------------- |
| PING     | Server alive check | `PING` → `PONG` | Redis server health check   |
| INFO     | Server info        | `INFO`          | Server stats / memory usage |
| FLUSHDB  | Current DB delete  | `FLUSHDB`       | Dev database clear করা      |
| FLUSHALL | সব DB delete       | `FLUSHALL`      | Redis reset করা             |
| DBSIZE   | Key count in DB    | `DBSIZE`        | DB size monitor করা         |

---

### Go + Redis Backend টিপস

* **JSON cache**: `SET`/`GET` অথবা `Hash` ব্যবহার করা যায়।
* **Cache Aside + EXPIRE**: stale data এড়িয়ে চলে।
* **Realtime messaging**: Pub/Sub ব্যবহার করা ভালো।
* **Key naming**: `user:profile:1`, `posts:page:1`, `session:token123`।
* **Large scale**: Pipeline, transactions, TTL combine করলে high-performance backend পাওয়া যায়।
