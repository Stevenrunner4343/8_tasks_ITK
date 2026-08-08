package main

import "fmt"

func main() {
	fmt.Println("")
}

/*

# 1. Создаёте репозиторий как обычно
echo "# go-core-task-ITK" >> README.md
git init
git add README.md
git commit -m "first commit"
git branch -M main
git remote add origin https://github.com/Stevenrunner4343/go-core-task-ITK.git
git push -u origin main

# 2. А теперь ДОПОЛНИТЕЛЬНО создаёте директорию go-core-task
mkdir go-core-task

# 3. Переходите в неё
cd go-core-task

# 4. Создаёте ветку для первого задания (от main)
git checkout -b task1

# 5. Создаёте папку для задания 1
mkdir task1

# 6. Создаёте файл с кодом (можно через редактор)
touch task1/main.go
# или откройте редактор и напишите код:
# code task1/main.go

# 7. Добавляете всё в Git
git add .
git commit -m "feat: add task1"

# 8. Возвращаетесь в main и создаёте ветку для задания 2
git checkout main
git checkout -b task2

# 9. Создаёте папку для задания 2
mkdir task2
touch task2/main.go
git add .
git commit -m "feat: add task2"

# 10. И так для каждого задания...

# 11. Когда всё готово, сливаете ветки в main
git checkout main
git merge task1
git merge task2
# ...

# 12. Пушите всё на GitHub
git push origin main*/
