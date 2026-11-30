package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const timerScript = `
<script>
function updateTimers() {
    const now = Math.floor(Date.now() / 1000);
    document.querySelectorAll('.timer').forEach(el => {
        const end = parseInt(el.getAttribute('data-end'));
        const diff = end - now;
        if (diff <= 0) {
            el.textContent = 'Торги завершены';
        } else {
            const h = Math.floor(diff / 3600);
            const m = Math.floor((diff % 3600) / 60);
            const s = diff % 60;
            el.textContent = 'Осталось: ' +
                String(h).padStart(2, '0') + ':' +
                String(m).padStart(2, '0') + ':' +
                String(s).padStart(2, '0');
        }
    });
}
setInterval(updateTimers, 1000);
updateTimers();
</script>`

func homeHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := os.ReadFile("lots.txt")
	lines := strings.Split(string(data), "\n")

	fmt.Fprintf(w, `<!DOCTYPE html>
		<html>
		<head>
    		<meta charset="UTF-8">
    		<title>ГЛАВНАЯ</title>
    		<link rel="stylesheet" href="/style.css">
		</head>
		<body>
    		<div class="nav">
        		<a href="/create" class="btn">НОВЫЙ ЛОТ</a>
    		</div>
    		<h1 class="page-title">ВСЕ ТОРГИ</h1>`)

	for i, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 7 {
			continue
		}

		lotType := parts[0]
		title := parts[1]
		price := parts[3]
		leader := parts[4]
		imgPath := parts[5]
		endTime := parts[6]

		badgeClass := "badge-auction"
		if lotType == "Тендер" {
			badgeClass = "badge-tender"
		}

		imgHTML := ""
		if imgPath != "" {
			imgHTML = fmt.Sprintf(`<img src="%s" class="card-img" alt="Фото лота">`, imgPath)
		}

		fmt.Fprintf(w, `
        <div class="card">
            %s
            <span class="badge %s">%s</span>
            <span class="time-badge timer" data-end="%s">Загрузка...</span>
            <h3 class="card-title"><a href="/lot?id=%d">%s</a></h3>
            <p class="card-price">Цена: <b>%s руб.</b> (Лидер: %s)</p>
			<a class="card-btn" href="/lot?id=%d">СДЕЛАТЬ СТАВКУ</a>
        </div>`, imgHTML, badgeClass, lotType, endTime, i, title, price, leader, i)
	}

	fmt.Fprintf(w, `%s</body></html>`, timerScript)
}

func createHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		r.ParseMultipartForm(10 << 20)

		lotType := r.FormValue("type")
		title := r.FormValue("title")
		desc := r.FormValue("desc")
		price := r.FormValue("price")

		desc = strings.ReplaceAll(desc, "\r\n", "\\n")
		desc = strings.ReplaceAll(desc, "\n", "\\n")

		imgPath := ""
		file, header, err := r.FormFile("image")
		if err == nil {
			defer file.Close()
			os.MkdirAll("img", 0755)

			fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
			savePath := "img/" + fileName

			dst, err := os.Create(savePath)
			if err == nil {
				defer dst.Close()
				io.Copy(dst, file)
				imgPath = "/" + savePath
			}
		}

		minutes, _ := strconv.Atoi(r.FormValue("duration"))
		endTime := time.Now().Add(time.Duration(minutes) * time.Minute).Unix()

		oldData, _ := os.ReadFile("lots.txt")
		newLine := lotType + "|" + title + "|" + desc + "|" + price + "|Нет ставок|" + imgPath + "|" + strconv.FormatInt(endTime, 10) + "\n"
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
    		<form method="POST" enctype="multipart/form-data" class="form-box">
        		<select name="type" class="input-field">
            		<option value="Аукцион">Аукцион (цена вверх)</option>
            		<option value="Тендер">Тендер (цена вниз)</option>
        		</select>
        		<input type="text" name="title" class="input-field" placeholder="Название" required>
        		<textarea name="desc" class="input-field textarea-field" placeholder="Описание" required></textarea>
        		<input type="number" name="price" class="input-field" placeholder="Начальная цена" required>
        		<label class="file-label">Время жизни лота:</label>
        		<select name="duration" class="input-field">
            		<option value="1">1 минута</option>
            		<option value="5">5 минут</option>
            		<option value="15">15 минут</option>
            		<option value="60">1 час</option>
           		 <option value="1440">24 часа</option>
        		</select>
       		 <label class="file-label">Картинка лота:</label>
       		 <input type="file" name="image" accept="image/*" class="input-field">
       		 <button type="submit" class="btn">СОЗДАТЬ</button>
    		</form>
		</body>
		</html>`)
}

func lotHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))

	data, _ := os.ReadFile("lots.txt")
	lines := strings.Split(string(data), "\n")
	if id < 0 || id >= len(lines) || lines[id] == "" {
		http.NotFound(w, r)
		return
	}

	parts := strings.Split(lines[id], "|")
	if len(parts) < 7 {
		http.NotFound(w, r)
		return
	}

	lotType := parts[0]
	title := parts[1]
	desc := strings.ReplaceAll(parts[2], "\\n", "<br>")
	price, _ := strconv.Atoi(parts[3])
	leader := parts[4]
	imgPath := parts[5]
	endTime, _ := strconv.ParseInt(parts[6], 10, 64)
	isActive := time.Now().Unix() < endTime

	if r.Method == "POST" && isActive {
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

	imgHTML := ""
	if imgPath != "" {
		imgHTML = fmt.Sprintf(`<img src="%s" class="lot-img" alt="Фото лота">`, imgPath)
	}

	bottomHTML := fmt.Sprintf(`<div class="card"><h3>Торги завершены! Победитель: %s</h3></div>`, leader)
	if isActive {
		bottomHTML = `
        <form method="POST" class="form-box">
            <h3>СДЕЛАТЬ СТАВКУ</h3>
            <input type="text" name="name" class="input-field" placeholder="Ваше имя" required>
            <input type="number" name="price" class="input-field" placeholder="Ваша цена" required>
            <button type="submit" class="btn">Подтвердить ставку</button>
        </form>`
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
        		<span class="time-badge timer" data-end="%d">Загрузка...</span>
        		<h1 class="lot-title">%s</h1>
        		%s
        		<p class="lot-desc">%s</p>
        		<div class="price-box">
            		<p class="current-price">Текущая цена: <b>%d руб.</b></p>
            		<p class="current-leader">Лидер: <b>%s</b></p>
        		</div>
    		</div>
    		%s
    		%s
		</body>
		</html>`, title, badgeClass, lotType, endTime, title, imgHTML, desc, price, leader, bottomHTML, timerScript)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/create", createHandler)
	http.HandleFunc("/lot", lotHandler)

	http.Handle("/style.css", http.FileServer(http.Dir(".")))
	http.Handle("/img/", http.StripPrefix("/img/", http.FileServer(http.Dir("img"))))

	fmt.Println("Сервер работает на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
