# Lutil

Laur's personal go utils he needs for his personal projects.

I don't recomend using any component from here for anything serious.

# dbuild

```go
dbuild.CreateWith().
    Postgress().
    Local(mysqlUser(), mysqlPassword()).
    CreateAndUseDB(dbName).
    InitializeFromFiles("file1.sql", "file2.sql").
    Build()
```
