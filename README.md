# go-dedupe

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

按内容 SHA-256 找出重复文件，把内容相同的文件路径归到一组列出来。

## 安装

```bash
go build -o go-dedupe.exe
```

## 用法

```bash
go-dedupe a.jpg b.jpg c.jpg
```

输出示例：

```
重复组 #1:
  a.jpg
  b.jpg
```

## 说明

零依赖纯 Go。只对内容哈希，文件名不同但内容相同也会被归为一组；读不了的文件会跳过并提示。
