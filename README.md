## Just an expense tracker

`/`:
  - Adding an individual purchase
  - Deleting purchases
  - Displaying all purchases for the month (grouped by day)
      - Ability to filter by month, category, ans store

`/category`:
  - Adding categories
  - Deleting categories
  - Displaying expenses by category

`/store`:
  - Adding a store
  - Deleting stores
  - Displaying expenses by store

### Stack and technologies

- Go
  - html/template
  - database/sql
  - modernc.org/sqlite (sqlite3 driver)
- sqlite3
- html/css/js

### Configuration

Creating db and tables:

```sh
sqlite3 app.db < init.sql
```

Run application:

```sh
go run .
```

Build applicatoin:

```sh
go build .
```

### Some screenshots

**Main page**
![main_page](assets/main.png)

**Add new purchase**
![add_purchase](assets/add.png)

**Category page**
![categories](assets/cats.png)
