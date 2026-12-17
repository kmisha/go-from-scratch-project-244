# Вычислитель отличий на Go

[![CI](https://github.com/kmisha/go-from-scratch-project-244/actions/workflows/ci.yml/badge.svg)](https://github.com/kmisha/go-from-scratch-project-244/actions/workflows/ci.yml)
[![hexlet-check](https://github.com/kmisha/go-from-scratch-project-244/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/kmisha/go-from-scratch-project-244/actions)

Консольная утилита для сравнения вложенных структур (JSON, YAML)

Учебный проект Хекслета: https://ru.hexlet.io/programs/go-from-scratch


## Стек

- Go

## Установка

Установите Go 1.26 или новее и Make.

```bash
git clone https://github.com/kmisha/go-from-scratch-project-244.git
cd go-from-scratch-project-244
make build
```

## Использование

```bash
./bin/gendiff testdata/fixture/file1.json testdata/fixture/file2.json
./bin/gendiff -f plain testdata/fixture/before.yaml testdata/fixture/after.yaml
./bin/gendiff --format json testdata/fixture/before.json testdata/fixture/after.yaml
```

По умолчанию `stylish` показывает дерево. Знак `-` отмечает старое значение, `+` отмечает новое. Формат `plain` перечисляет изменения по путям ключей. Формат `json` возвращает объект с полем `diff`, содержащим упорядоченный массив узлов с полями `key`, `type`, `oldValue`, `newValue` и вложенными `children`.

Из Go вызовите `code.GenDiff(path1, path2, format)`. Пустое имя формата выбирает `stylish`. Поддерживаются файлы с расширениями .json, .yml и .yaml с объектом на верхнем уровне.

## Записи запусков

- [Плоский JSON](docs/flat.cast)
- [Плоский YAML](docs/yaml.cast)
- [Вложенные объекты](docs/nested.cast)
- [Текстовый отчёт](docs/plain.cast)
- [Вывод JSON](docs/json.cast)

Воспроизведите запись командой `asciinema play docs/flat.cast`, подставив нужное имя файла.

## Проверки

`make test` запускает тесты. Команда `make test-coverage` проверяет покрытие библиотеки и внутренних пакетов с порогом 80%. Для `make lint` нужен golangci-lint v2 в PATH или bin/.

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.
