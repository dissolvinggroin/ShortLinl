package console

import (
	"bufio"
	"fmt"
	"os"
	"shortlink/models"
	"shortlink/storage"
	"strconv"
	"strings"
	"time"
)

func Run(store *storage.Storage) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n========== ShortLink ==========")
		fmt.Println("1. Управление пользователями")
		fmt.Println("2. Управление ссылками")
		fmt.Println("3. Управление тегами")
		fmt.Println("4. Просмотр кликов")
		fmt.Println("0. Выход")
		fmt.Print("Выберите пункт: ")

		choice := readLine(reader)
		switch choice {
		case "1":
			usersMenu(reader, store)
		case "2":
			linksMenu(reader, store)
		case "3":
			tagsMenu(reader, store)
		case "4":
			clicksMenu(reader, store)
		case "0":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Неверный ввод.")
		}
	}
}

// ==================== USERS ====================

func usersMenu(reader *bufio.Reader, store *storage.Storage) {
	for {
		fmt.Println("\n--- Пользователи ---")
		fmt.Println("1. Список пользователей")
		fmt.Println("2. Добавить пользователя")
		fmt.Println("3. Редактировать пользователя")
		fmt.Println("4. Удалить пользователя")
		fmt.Println("0. Назад")
		fmt.Print("Выберите пункт: ")

		choice := readLine(reader)
		switch choice {
		case "1":
			listUsers(store)
		case "2":
			addUser(reader, store)
		case "3":
			editUser(reader, store)
		case "4":
			deleteUser(reader, store)
		case "0":
			return
		}
	}
}

func listUsers(store *storage.Storage) {
	if len(store.Users) == 0 {
		fmt.Println("Пользователей нет.")
		return
	}
	fmt.Printf("%-5s %-20s %-30s %-20s\n", "ID", "Имя", "Email", "Создан")
	for _, u := range store.Users {
		fmt.Printf("%-5d %-20s %-30s %-20s\n", u.ID, u.Username, u.Email, u.CreatedAt.Format("2006-01-02 15:04"))
	}
}

func addUser(reader *bufio.Reader, store *storage.Storage) {
	fmt.Print("Имя пользователя: ")
	username := readLine(reader)
	fmt.Print("Email: ")
	email := readLine(reader)

	user := models.User{
		ID:        store.NextUserID(),
		Username:  username,
		Email:     email,
		CreatedAt: time.Now(),
	}
	store.AddUser(user)
	fmt.Printf("Пользователь #%d создан.\n", user.ID)
}

func editUser(reader *bufio.Reader, store *storage.Storage) {
	listUsers(store)
	fmt.Print("ID пользователя для редактирования: ")
	id := readInt(reader)
	if id == 0 {
		return
	}
	u := store.GetUserByID(id)
	if u == nil {
		fmt.Println("Пользователь не найден.")
		return
	}
	fmt.Printf("Новое имя (текущее: %s): ", u.Username)
	username := readLine(reader)
	if username == "" {
		username = u.Username
	}
	fmt.Printf("Новый email (текущий: %s): ", u.Email)
	email := readLine(reader)
	if email == "" {
		email = u.Email
	}
	store.UpdateUser(id, username, email)
	fmt.Println("Пользователь обновлён.")
}

func deleteUser(reader *bufio.Reader, store *storage.Storage) {
	listUsers(store)
	fmt.Print("ID пользователя для удаления: ")
	id := readInt(reader)
	if store.DeleteUser(id) {
		fmt.Println("Пользователь удалён.")
	} else {
		fmt.Println("Пользователь не найден.")
	}
}

// ==================== LINKS ====================

func linksMenu(reader *bufio.Reader, store *storage.Storage) {
	for {
		fmt.Println("\n--- Ссылки ---")
		fmt.Println("1. Список ссылок")
		fmt.Println("2. Добавить ссылку")
		fmt.Println("3. Редактировать ссылку")
		fmt.Println("4. Удалить ссылку")
		fmt.Println("0. Назад")
		fmt.Print("Выберите пункт: ")

		choice := readLine(reader)
		switch choice {
		case "1":
			listLinks(store)
		case "2":
			addLink(reader, store)
		case "3":
			editLink(reader, store)
		case "4":
			deleteLink(reader, store)
		case "0":
			return
		}
	}
}

func listLinks(store *storage.Storage) {
	if len(store.Links) == 0 {
		fmt.Println("Ссылок нет.")
		return
	}
	fmt.Printf("%-5s %-12s %-40s %-8s %-20s\n", "ID", "Код", "Оригинальный URL", "UserID", "Создана")
	for _, l := range store.Links {
		fmt.Printf("%-5d %-12s %-40s %-8d %-20s\n", l.ID, l.ShortCode, l.OriginalURL, l.UserID, l.CreatedAt.Format("2006-01-02 15:04"))
	}
}

func addLink(reader *bufio.Reader, store *storage.Storage) {
	fmt.Print("Оригинальный URL: ")
	url := readLine(reader)
	fmt.Print("Короткий код (или пусто для автогенерации): ")
	code := readLine(reader)
	if code == "" {
		code = generateShortCode(store)
	}
	fmt.Print("ID пользователя (владелец): ")
	userID := readInt(reader)

	link := models.Link{
		ID:          store.NextLinkID(),
		ShortCode:   code,
		OriginalURL: url,
		UserID:      userID,
		CreatedAt:   time.Now(),
	}
	store.AddLink(link)
	fmt.Printf("Ссылка #%d создана. Короткий код: %s\n", link.ID, link.ShortCode)
}

func editLink(reader *bufio.Reader, store *storage.Storage) {
	listLinks(store)
	fmt.Print("ID ссылки для редактирования: ")
	id := readInt(reader)
	l := store.GetLinkByID(id)
	if l == nil {
		fmt.Println("Ссылка не найдена.")
		return
	}
	fmt.Printf("Новый URL (текущий: %s): ", l.OriginalURL)
	url := readLine(reader)
	if url == "" {
		url = l.OriginalURL
	}
	fmt.Printf("Новый короткий код (текущий: %s): ", l.ShortCode)
	code := readLine(reader)
	if code == "" {
		code = l.ShortCode
	}
	store.UpdateLink(id, url, code)
	fmt.Println("Ссылка обновлена.")
}

func deleteLink(reader *bufio.Reader, store *storage.Storage) {
	listLinks(store)
	fmt.Print("ID ссылки для удаления: ")
	id := readInt(reader)
	if store.DeleteLink(id) {
		fmt.Println("Ссылка удалена.")
	} else {
		fmt.Println("Ссылка не найдена.")
	}
}

// ==================== TAGS ====================

func tagsMenu(reader *bufio.Reader, store *storage.Storage) {
	for {
		fmt.Println("\n--- Теги ---")
		fmt.Println("1. Теги по ссылке")
		fmt.Println("2. Добавить тег")
		fmt.Println("3. Удалить тег")
		fmt.Println("0. Назад")
		fmt.Print("Выберите пункт: ")

		choice := readLine(reader)
		switch choice {
		case "1":
			listTagsByLink(reader, store)
		case "2":
			addTag(reader, store)
		case "3":
			deleteTag(reader, store)
		case "0":
			return
		}
	}
}

func listTagsByLink(reader *bufio.Reader, store *storage.Storage) {
	fmt.Print("ID ссылки: ")
	linkID := readInt(reader)
	tags := store.GetTagsByLinkID(linkID)
	if len(tags) == 0 {
		fmt.Println("Тегов нет.")
		return
	}
	for _, t := range tags {
		fmt.Printf("  [%d] %s\n", t.ID, t.Name)
	}
}

func addTag(reader *bufio.Reader, store *storage.Storage) {
	fmt.Print("ID ссылки: ")
	linkID := readInt(reader)
	if store.GetLinkByID(linkID) == nil {
		fmt.Println("Ссылка не найдена.")
		return
	}
	fmt.Print("Название тега: ")
	name := readLine(reader)

	tag := models.Tag{
		ID:     store.NextTagID(),
		Name:   name,
		LinkID: linkID,
	}
	store.AddTag(tag)
	fmt.Printf("Тег #%d добавлен.\n", tag.ID)
}

func deleteTag(reader *bufio.Reader, store *storage.Storage) {
	fmt.Print("ID тега для удаления: ")
	id := readInt(reader)
	if store.DeleteTag(id) {
		fmt.Println("Тег удалён.")
	} else {
		fmt.Println("Тег не найден.")
	}
}

// ==================== CLICKS ====================

func clicksMenu(reader *bufio.Reader, store *storage.Storage) {
	fmt.Print("ID ссылки для просмотра кликов: ")
	linkID := readInt(reader)
	clicks := store.GetClicksByLinkID(linkID)
	if len(clicks) == 0 {
		fmt.Println("Кликов нет.")
		return
	}
	fmt.Printf("%-5s %-20s %-16s %-30s\n", "ID", "Время", "IP", "User-Agent")
	for _, c := range clicks {
		fmt.Printf("%-5d %-20s %-16s %-30s\n", c.ID, c.Timestamp.Format("2006-01-02 15:04"), c.IPAddress, c.UserAgent)
	}
}

// ==================== HELPERS ====================

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func readInt(reader *bufio.Reader) int {
	text := readLine(reader)
	n, _ := strconv.Atoi(text)
	return n
}

func generateShortCode(store *storage.Storage) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for {
		code := ""
		t := time.Now().UnixNano()
		for i := 0; i < 6; i++ {
			code += string(chars[t%int64(len(chars))])
			t /= int64(len(chars))
		}
		if store.GetLinkByShortCode(code) == nil {
			return code
		}
	}
}
