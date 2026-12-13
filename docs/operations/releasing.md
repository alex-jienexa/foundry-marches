# Создание релизов

Релиз создаётся тегом вида `vMAJOR.MINOR.PATCH`, например `v0.2.1`.

## Перед созданием релиза

1. Убедиться, что нужные изменения уже влиты в `main` и CI зелёный.
2. Убедиться, что workflow **Publish production images** успешно собрал образы для последнего commit в `main`.
3. Убедиться, что тег ещё не существует.

## Создание релиза

В локальном клоне:

```bash
git checkout main
git pull --ff-only origin main
git tag -a v0.2.1 -m "Release v0.2.1"
git push origin v0.2.1
```

Можно также создать тег в GitHub через **Releases → Draft a new release**, выбрать существующий тег или создать новый. Рекомендуемый путь — push annotated tag из команд выше: workflow сам создаст draft release после сборки образов.

## Что сделает GitHub Actions

При push тега `vX.Y.Z` workflow **Publish production images**:

- соберёт и опубликует API и Discord Bot в GHCR;
- добавит теги `vX.Y.Z` и `sha-<commit>` к образам;
- соберёт deployment bundle;
- проверит, что тег указывает на commit, достижимый из `main`;
- создаст Draft GitHub Release и приложит `foundry-marches-deployment-bundle.tar.gz`.

При обычном push в `main` workflow публикует обновлённые образы с тегами `latest` и `sha-<commit>`. Сам GitHub Release при этом не создаётся.

## Автоматический текст релиза

Текст генерирует GitHub CLI через GitHub Release Notes API (`--generate-notes`). GitHub собирает изменения после предыдущего опубликованного релиза, в первую очередь по merged pull requests, и раскладывает их по категориям из `.github/release.yml`.

Категории задаются labels у Pull Request:

- `feature` / `enhancement` → Features;
- `bug` / `bugfix` → Bug Fixes;
- `security` / `operations` → Security & Operations;
- `chore`, `maintenance`, `dependencies`, `ci`, `documentation` → Maintenance;
- остальные labels → Other Changes.

PR с labels `skip-changelog`, `duplicate` или `invalid` исключаются. Если PR не имеет подходящего label, он попадёт в Other Changes.

Workflow создаёт именно **Draft**, а не публикует релиз сразу: откройте **Releases → Drafts**, проверьте автоматически составленный текст, при необходимости отредактируйте его и нажмите **Publish release**. GHCR Packages будут доступны во вкладке **Packages** репозитория; в сам релиз будет приложен deployment bundle.

Для следующего релиза повторите процедуру с новым тегом, например `v0.2.2`. Не перемещайте и не переиспользуйте опубликованные version tags.
