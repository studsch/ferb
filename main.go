package main

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // just check (without cgo)
)

const dateOutputFormat = "02.01.2006"

//go:embed templates/*.html static/*
var files embed.FS

type App struct {
	tmpl *template.Template
	db   *sql.DB
}

func main() {
	tmpl := template.Must(template.ParseFS(files, "templates/*.html"))
	staticFS, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", "file:app.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal(err)
	}

	app := App{
		tmpl: tmpl,
		db:   db,
	}

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix(
		"/static/", http.FileServer(http.FS(staticFS)),
	))
	mux.HandleFunc("GET /{$}", app.handleIndex)
	mux.HandleFunc("POST /purchase/add", app.handlePurchaseAdd)
	mux.HandleFunc("POST /purchase/delete", app.handlePurchaseDelete)

	mux.HandleFunc("GET /category", app.handleCategory)
	mux.HandleFunc("POST /category/add", app.handleCategoryAdd)
	mux.HandleFunc("POST /category/delete", app.handleCategoryDelete)

	mux.HandleFunc("GET /store", app.handleStore)
	mux.HandleFunc("POST /store/add", app.handleStoreAdd)
	mux.HandleFunc("POST /store/delete", app.handleStoreDelete)

	log.Fatal(http.ListenAndServe(":8000", mux))
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fMon := q.Get("month")
	fCID, _ := strconv.ParseInt(q.Get("category"), 10, 64)
	fSID, _ := strconv.ParseInt(q.Get("store"), 10, 64)
	filters := Filters{
		Month:      fMon,
		CategoryID: fCID,
		StoreID:    fSID,
	}

	now := time.Now()
	dateOnly := now.Format(time.DateOnly)
	firstDate, err := getFirtPurchaseDate(a.db)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			firstDate = time.Now().Format(time.DateOnly)
		} else {
			log.Printf("error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	months, err := getMonthsBetween(firstDate, dateOnly)
	if err != nil {
		log.Printf("2error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	c, err := getAllCategories(a.db)
	if err != nil {
		log.Printf("3error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s, err := getAllStores(a.db)
	if err != nil {
		log.Printf("4error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	p, err := getPurchasesMonth(a.db, dateOnly, filters)
	if err != nil {
		log.Printf("error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Today":      now.Format(time.DateOnly),
		"Months":     months,
		"Categories": c,
		"Stores":     s,
		"Purchases":  p,
		"Filters":    filters,
	}
	if err := a.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		log.Printf("error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func (a *App) handlePurchaseAdd(w http.ResponseWriter, r *http.Request) {
	pName := r.FormValue("product-name")
	pQuantity, _ := strconv.ParseFloat(r.FormValue("product-quantity"), 64)
	pPrice, _ := strconv.ParseInt(r.FormValue("product-price"), 10, 64)
	pCategoryID, _ := strconv.ParseInt(r.FormValue("product-category"), 10, 64)
	pStoreID, _ := strconv.ParseInt(r.FormValue("product-store"), 10, 64)
	pDate := r.FormValue("product-date")
	pID, err := createPurchase(a.db, pName, pQuantity, pPrice, pCategoryID, pStoreID, pDate)
	params := url.Values{}
	u := url.URL{Path: "/"}
	if err != nil {
		log.Printf("error: %v", err)
		params.Add("error", err.Error())
		u.RawQuery = params.Encode()
		http.Redirect(w, r, u.String(), http.StatusSeeOther)
		return
	}
	params.Add("info", fmt.Sprintf("purchase (id=%d) added", pID))
	u.RawQuery = params.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
	return
}
func (a *App) handlePurchaseDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	err := deletePurchase(a.db, id)
	params := url.Values{}
	u := url.URL{Path: "/"}
	if err != nil {
		log.Printf("error: %v", err)
		params.Add("error", err.Error())
		u.RawQuery = params.Encode()
		http.Redirect(w, r, u.String(), http.StatusSeeOther)
		return
	}
	params.Add("info", fmt.Sprintf("purchase (id=%d) deleted", id))
	u.RawQuery = params.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
	return
}

func (a *App) handleCategory(w http.ResponseWriter, r *http.Request) {
	cats, err := getCategoryInfo(a.db)
	if err != nil {
		log.Printf("error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	catForms := [3]string{"категория", "категории", "категорий"}
	data := map[string]any{
		"Categories": cats,
		"CatCount":   pluralize(len(cats), catForms),
	}
	if err := a.tmpl.ExecuteTemplate(w, "categories.html", data); err != nil {
		log.Printf("error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func (a *App) handleCategoryAdd(w http.ResponseWriter, r *http.Request) {
	params := url.Values{}
	u := url.URL{Path: "/category"}
	cID, err := createCategory(a.db, r.FormValue("category-name"), r.FormValue("category-emoji"))
	if err != nil {
		log.Printf("error: %v", err)
		params.Add("error", err.Error())
		u.RawQuery = params.Encode()
		http.Redirect(w, r, u.String(), http.StatusSeeOther)
		return
	}
	params.Add("info", fmt.Sprintf("category (id=%d) added", cID))
	u.RawQuery = params.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
	return
}
func (a *App) handleCategoryDelete(w http.ResponseWriter, r *http.Request) {
	params := url.Values{}
	u := url.URL{Path: "/category"}
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	err := deleteCategory(a.db, id)
	if err != nil {
		log.Printf("error: %v", err)
		params.Add("error", err.Error())
		u.RawQuery = params.Encode()
		http.Redirect(w, r, u.String(), http.StatusSeeOther)
		return
	}
	params.Add("info", fmt.Sprintf("category (id=%d) deleted", id))
	u.RawQuery = params.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
	return
}

func (a *App) handleStore(w http.ResponseWriter, r *http.Request) {
	stores, err := getStoreInfo(a.db)
	if err != nil {
		log.Printf("error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	storesForms := [3]string{"магазин", "магазина", "магазинов"}
	data := map[string]any{
		"Stores":      stores,
		"StoresCount": pluralize(len(stores), storesForms),
	}
	if err := a.tmpl.ExecuteTemplate(w, "stores.html", data); err != nil {
		log.Printf("error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func (a *App) handleStoreAdd(w http.ResponseWriter, r *http.Request) {
	params := url.Values{}
	u := url.URL{Path: "/store"}
	sID, err := createStore(a.db, r.FormValue("store-name"), r.FormValue("store-emoji"))
	if err != nil {
		log.Printf("error: %v", err)
		params.Add("error", err.Error())
		u.RawQuery = params.Encode()
		http.Redirect(w, r, u.String(), http.StatusSeeOther)
		return
	}
	params.Add("info", fmt.Sprintf("store (id=%d) added", sID))
	u.RawQuery = params.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
	return
}
func (a *App) handleStoreDelete(w http.ResponseWriter, r *http.Request) {
	params := url.Values{}
	u := url.URL{Path: "/store"}
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	err := deleteStore(a.db, id)
	if err != nil {
		log.Printf("error: %v", err)
		params.Add("error", err.Error())
		u.RawQuery = params.Encode()
		http.Redirect(w, r, u.String(), http.StatusSeeOther)
		return
	}
	params.Add("info", fmt.Sprintf("store (id=%d) deleted", id))
	u.RawQuery = params.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
	return
}

type Category struct {
	ID    int64
	Name  string
	Emoji string
	Share int64
	Spent int64
}
type Store struct {
	ID    int64
	Name  string
	Emoji string
	Share int64
	Spent int64
}
type Purchase struct {
	ID          int64
	ProductName string
	Quantity    float64
	Price       int64
	Date        string
	Category    Category
	Store       Store
}
type PurchasesByDay struct {
	Date      string
	Count     int64
	Price     int64
	Purchases []*Purchase
}
type PurchasesByMonth struct {
	Date      string
	Count     int64
	Price     int64
	Purchases []*PurchasesByDay
}
type Month struct {
	DateOnly         string
	DateOutputFormat string
}
type Filters struct {
	Month      string
	CategoryID int64
	StoreID    int64
}

func getAllCategories(db *sql.DB) ([]*Category, error) {
	rows, err := db.Query(`SELECT id, name, emoji FROM category ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []*Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Emoji); err != nil {
			return nil, err
		}
		cats = append(cats, &c)
	}
	return cats, rows.Err()
}
func getAllStores(db *sql.DB) ([]*Store, error) {
	rows, err := db.Query(`SELECT id, name, emoji FROM store ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stores []*Store
	for rows.Next() {
		var s Store
		if err := rows.Scan(&s.ID, &s.Name, &s.Emoji); err != nil {
			return nil, err
		}
		stores = append(stores, &s)
	}
	return stores, rows.Err()
}

func getPurchasesMonth(db *sql.DB, date string, filters Filters) (*PurchasesByMonth, error) {
	var sb strings.Builder
	sb.WriteString(`
SELECT
	p.id, p.product_name, p.quantity, p.price, p.date,
	c.id, c.name, c.emoji,
	s.id, s.name, s.emoji
FROM purchase p
JOIN category c ON c.id = p.category_id
JOIN store    s ON s.id = p.store_id
WHERE 1=1`)

	args := make([]any, 0, 4)
	if filters.Month != "" {
		date = filters.Month
	}
	// set to the first day of the month
	yyyyMM := date[:7]
	date = yyyyMM + "-01"
	sb.WriteString(" AND p.date >= ? AND p.date < date(?, '+1 month')")
	args = append(args, date)
	args = append(args, date)

	if filters.CategoryID > 0 {
		sb.WriteString(" AND p.category_id = ?")
		args = append(args, filters.CategoryID)
	}
	if filters.StoreID > 0 {
		sb.WriteString(" AND p.store_id = ?")
		args = append(args, filters.StoreID)
	}

	sb.WriteString(" ORDER BY p.date DESC, p.id DESC")
	query := sb.String()
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	t, _ := time.Parse(time.DateOnly, date)
	out := &PurchasesByMonth{Date: t.Format(dateOutputFormat)[3:]}
	curDay := -1
	for rows.Next() {
		var p Purchase
		if err := rows.Scan(
			&p.ID, &p.ProductName, &p.Quantity, &p.Price, &p.Date,
			&p.Category.ID, &p.Category.Name, &p.Category.Emoji,
			&p.Store.ID, &p.Store.Name, &p.Store.Emoji,
		); err != nil {
			return nil, err
		}
		t, _ := time.Parse(time.DateOnly, p.Date)
		p.Date = t.Format(dateOutputFormat)

		if curDay == -1 || out.Purchases[curDay].Date != p.Date {
			out.Purchases = append(out.Purchases, &PurchasesByDay{Date: p.Date})
			curDay = len(out.Purchases) - 1
		}
		d := out.Purchases[curDay]
		d.Count += 1
		d.Price += p.Price
		d.Purchases = append(d.Purchases, &p)

		out.Count += 1
		out.Price += p.Price
	}

	return out, nil
}
func getFirtPurchaseDate(db *sql.DB) (string, error) {
	var out string
	err := db.QueryRow(`SELECT date FROM purchase ORDER BY date ASC, id ASC LIMIT 1`).Scan(&out)
	if err != nil {
		return "", err
	}
	t, err := time.Parse(time.DateOnly, out)
	return t.Format(time.DateOnly), nil
}
func createPurchase(db *sql.DB, name string, quantity float64, price, categoryID, storeID int64, date string) (int64, error) {
	res, err := db.Exec(`
INSERT INTO purchase(product_name, quantity, price, date, category_id, store_id)
VALUES (?,?,?,?,?,?)`, name, quantity, price, date, categoryID, storeID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
func deletePurchase(db *sql.DB, id int64) error {
	res, err := db.Exec(`DELETE FROM purchase WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func getCategoryInfo(db *sql.DB) ([]*Category, error) {
	rows, err := db.Query(`
WITH per_category AS (
	SELECT category_id, SUM(price) AS amount
	FROM purchase
	GROUP BY category_id
)
SELECT
	c.id, c.name, c.emoji,
	COALESCE(pc.amount, 0) as spent,
	COALESCE(
	CAST(
		ROUND(COALESCE(pc.amount, 0) * 100.0 / SUM(COALESCE(pc.amount, 0)) OVER (), 0) as INTEGER
	), 0) as share_p
FROM category c
LEFT JOIN per_category pc ON pc.category_id = c.id
ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []*Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Emoji, &c.Spent, &c.Share); err != nil {
			return nil, err
		}
		cats = append(cats, &c)
	}
	return cats, rows.Err()
}
func createCategory(db *sql.DB, name, emoji string) (int64, error) {
	res, err := db.Exec(`INSERT INTO category(name, emoji) VALUES (?,?)`, name, emoji)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
func deleteCategory(db *sql.DB, id int64) error {
	res, err := db.Exec(`DELETE FROM category WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func getStoreInfo(db *sql.DB) ([]*Store, error) {
	rows, err := db.Query(`
WITH per_store AS (
	SELECT store_id, SUM(price) AS amount
	FROM purchase
	GROUP BY store_id
)
SELECT
	s.id, s.name, s.emoji,
	COALESCE(ps.amount, 0) as spent,
	COALESCE(
	CAST(
		ROUND(COALESCE(ps.amount, 0) * 100.0 / SUM(COALESCE(ps.amount, 0)) OVER (), 0) as INTEGER
	), 0) as share_p
FROM store s
LEFT JOIN per_store ps ON ps.store_id = s.id
ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stores []*Store
	for rows.Next() {
		var s Store
		if err := rows.Scan(&s.ID, &s.Name, &s.Emoji, &s.Spent, &s.Share); err != nil {
			return nil, err
		}
		stores = append(stores, &s)
	}
	return stores, rows.Err()
}
func createStore(db *sql.DB, name, emoji string) (int64, error) {
	res, err := db.Exec(`INSERT INTO store(name, emoji) VALUES (?,?)`, name, emoji)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
func deleteStore(db *sql.DB, id int64) error {
	res, err := db.Exec(`DELETE FROM store WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func getMonthsBetween(start, end string) ([]Month, error) {
	var out []Month
	s, err := time.Parse(time.DateOnly, start)
	if err != nil {
		return nil, err
	}
	e, err := time.Parse(time.DateOnly, end)
	if err != nil {
		return nil, err
	}

	a := time.Date(s.Year(), s.Month(), 1, 0, 0, 0, 0, time.UTC)
	b := time.Date(e.Year(), e.Month(), 1, 0, 0, 0, 0, time.UTC)

	for !b.Before(a) {
		m := Month{
			DateOnly:         b.Format(time.DateOnly),
			DateOutputFormat: b.Format(dateOutputFormat)[3:],
		}
		out = append(out, m)
		b = b.AddDate(0, -1, 0)
	}

	return out, nil
}

func pluralize(n int, forms [3]string) string {
	if n%100 >= 11 && n%100 <= 19 {
		return fmt.Sprintf("%d %s", n, forms[2])
	}

	switch n % 10 {
	case 1:
		return fmt.Sprintf("%d %s", n, forms[0])
	case 2, 3, 4:
		return fmt.Sprintf("%d %s", n, forms[1])
	default:
		return fmt.Sprintf("%d %s", n, forms[2])
	}
}
