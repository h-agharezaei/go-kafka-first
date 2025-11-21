
# Kafka Practice with Golang

این پروژه برای **تمرین مفاهیم پایه Apache Kafka** با استفاده از **Golang** ساخته شده است.  
هدف یادگیری عملی **Topic، Partition، Offset و Consumer Group** است.

---

## 📦 پیش‌نیازها

- Docker و Docker Compose
- Golang 1.20+
- اینترنت برای Pull کردن Image های Kafka و Kafka UI

---

## 🐳 راه‌اندازی Kafka با Docker Compose

فایل `docker-compose.yml` شامل:

- Kafka Broker (با KRaft mode)
- Kafka UI برای مشاهده Topic و پیام‌ها

اجرای Kafka و Kafka UI:

```bash
docker-compose up -d
```

- Kafka: `localhost:9092`
- Kafka UI: [http://localhost:8080](http://localhost:8080)

> نکته: Kafka UI ممکن است چند ثانیه طول بکشد تا Kafka آماده شود.  

---

## 🏗 ساخت Topic

با Kafka UI:

1. وارد Kafka UI شو (`http://localhost:8080`)  
2. Cluster → Topics → Create Topic  
3. Topic: `my-topic`  
4. Partitions: 3  
5. Replication: 1  
6. Save  

یا از داخل کانتینر Kafka:

```bash
docker exec -it kafka /bin/bash
/opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --create --topic my-topic --partitions 3 --replication-factor 1
```

---

## 🚀 اجرای Producer

Producer پیام‌ها را به Topic می‌فرستد.  

```bash
go run producer.go
```

نمونه خروجی:

```
sent: key=key-1 value=message-1
sent: key=key-0 value=message-2
...
```

- هر پیام با یک **Key** به Partition مشخص ارسال می‌شود.

---

## 🥡 اجرای Consumer

Consumer پیام‌ها را می‌خواند و **Partition و Offset** را نمایش می‌دهد:

```bash
go run consumer.go
```

نمونه خروجی:

```
received: key=key-1 value=message-1 partition=1 offset=0
received: key=key-0 value=message-2 partition=0 offset=0
...
```

- `GroupID` مشخص می‌کند که چند Consumer پیام‌ها را بین خود تقسیم کنند.  
- Offset هر پیام نشان می‌دهد که پیام در کدام موقعیت Partition ذخیره شده است.

---

## 🔧 تمرین‌های پیشنهادی

- اجرای چند Producer همزمان برای دیدن تقسیم Partition  
- اجرای چند Consumer با یک `GroupID` برای مشاهده Rebalancing  
- استفاده از Key ثابت برای ارسال پیام‌ها به یک Partition خاص  
- ذخیره و خواندن پیام‌ها از Offset دلخواه  

---

## 📚 منابع

- [Apache Kafka Documentation](https://kafka.apache.org/documentation/)  
- [kafka-go GitHub](https://github.com/segmentio/kafka-go)  
- [Kafka UI](https://kafka-ui.provectus.io/)  

---

## ⚡ نتیجه

با این پروژه، شما مفاهیم پایه Kafka شامل:

- Topic  
- Partition  
- Offset  
- Key-based Partitioning  
- Consumer Group و Rebalancing  

را با Golang تمرین کرده‌اید.
