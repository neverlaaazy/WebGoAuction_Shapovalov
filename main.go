package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := os.ReadFile("lots.txt")
	lines := strings.Split(string(data), "\n")

	fmt.Fprintf(w, `<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>Главная</title>
			<link rel="stylesheet" href="/style.css">
		</head>
		<body>
			<div class="nav">
				<a href="/create" class="btn">НОВЫЙ ЛОТ</a>
			</div>
			<h1 class="page-title">Все торги</h1>`)

	for i, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 5 {
			continue
		}

		badgeClass := "badge-auction"
		if parts[0] == "Тендер" {
			badgeClass = "badge-tender"
		}

		fmt.Fprintf(w, `
		<div class="card">
			<span class="badge %s">%s</span>
			<h3 class="card-title"><a href="/lot?id=%d">%s</a></h3>
			<p class="card-price">Цена: <b>%s руб.</b> (Лидер: %s)</p>
		</div>`, badgeClass, parts[0], i, parts[1], parts[3], parts[4])
	}

	fmt.Fprintf(w, `</body></html>`)
}

func createHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		lotType := r.FormValue("type")
		title := r.FormValue("title")
		desc := r.FormValue("desc")
		price := r.FormValue("price")

		desc = strings.ReplaceAll(desc, "\r\n", "\\n")
		desc = strings.ReplaceAll(desc, "\n", "\\n")

		oldData, _ := os.ReadFile("lots.txt")
		newLine := lotType + "|" + title + "|" + desc + "|" + price + "|Нет ставок\n"
		os.WriteFile("lots.txt", append(oldData, []byte(newLine)...), 0644)

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	fmt.Fprintf(w, `<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>Создать</title>
			<link rel="stylesheet" href="/style.css">
		</head>
		<body>
			<div class="nav">
				<a href="/" class="link-back">НА ГЛАВНУЮ</a>
			</div>
			<h1 class="page-title">НОВЫЙ ЛОТ</h1>
			<form method="POST" class="form-box">
				<select name="type" class="input-field">
					<option value="Аукцион">Аукцион (цена вверх)</option>
					<option value="Тендер">Тендер (цена вниз)</option>
				</select>
				<input type="text" name="title" class="input-field" placeholder="Название" required>
				<textarea name="desc" class="input-field textarea-field" placeholder="Описание" required></textarea>
				<input type="number" name="price" class="input-field" placeholder="Начальная цена" required>
				<button type="submit" class="btn">Создать</button>
			</form>
		</body>
		</html>`)
}

func lotHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))

	data, _ := os.ReadFile("lots.txt")
	lines := strings.Split(string(data), "\n")
	parts := strings.Split(lines[id], "|")

	lotType := parts[0]
	title := parts[1]
	desc := strings.ReplaceAll(parts[2], "\\n", "<br>")
	price, _ := strconv.Atoi(parts[3])
	leader := parts[4]

	if r.Method == "POST" {
		newPrice, _ := strconv.Atoi(r.FormValue("price"))
		bidderName := r.FormValue("name")

		if (lotType == "Аукцион" && newPrice > price) || (lotType == "Тендер" && newPrice < price) {
			parts[3] = strconv.Itoa(newPrice)
			parts[4] = bidderName
			lines[id] = strings.Join(parts, "|")
			os.WriteFile("lots.txt", []byte(strings.Join(lines, "\n")), 0644)
		}

		http.Redirect(w, r, fmt.Sprintf("/lot?id=%d", id), http.StatusSeeOther)
		return
	}

	badgeClass := "badge-auction"
	if lotType == "Тендер" {
		badgeClass = "badge-tender"
	}

	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<link rel="stylesheet" href="/style.css">
</head>
<body>
	<div class="nav">
		<a href="/" class="link-back">НА ГЛАВНУЮ</a>
	</div>
	<div class="card">
		<span class="badge %s">%s</span>
		<h1 class="lot-title">%s</h1>
		<p class="lot-desc">%s</p>
		<div class="price-box">
			<p class="current-price">Текущая цена: <b>%d руб.</b></p>
			<p class="current-leader">Лидер: <b>%s</b></p>
		</div>
	</div>

	<form method="POST" class="form-box">
		<h3>СДЕЛАТЬ СТАВКУ</h3>
		<input type="text" name="name" class="input-field" placeholder="Ваше имя" required>
		<input type="number" name="price" class="input-field" placeholder="Ваша цена" required>
		<button type="submit" class="btn">ПОДТВЕРДИТЬ</button>
	</form>
</body>
</html>`, title, badgeClass, lotType, title, desc, price, leader)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/create", createHandler)
	http.HandleFunc("/lot", lotHandler)

	http.Handle("/style.css", http.FileServer(http.Dir(".")))

	fmt.Println("Сервер работает на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
