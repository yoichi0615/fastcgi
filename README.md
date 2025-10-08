## 概要
CGIとFastCGIの違いを理解するため、Nginx + Goを使って両方のプログラムを動かしてプロセスIDの変化を確認します。

## 構成

```
CGI/
├── cgi/                 
│   ├── Dockerfile
│   └── hello.go        
├── fastcgi/            
│   ├── Dockerfile
│   └── main.go         
├── nginx/              
│   ├── Dockerfile
│   ├── nginx.conf
│   └── fastcgi_params
└── docker-compose.yml
```



### 2. CGIで10回実行してみる

```bash
for i in $(seq 1 10); do curl http://localhost:8080/cgi/hello; done
```


```bash
for i in $(seq 1 10); do curl http://localhost:8080/fastcgi/; done
```

