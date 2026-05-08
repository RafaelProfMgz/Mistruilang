# Skill: Loja de extensões (Store)

## O que é

Uma loja integrada onde o usuário navega, busca e instala extensões (temas e futuros plugins) com um clique.

## Pacotes envolvidos

| Pacote | Responsabilidade |
|---|---|
| `internal/store/catalog.go` | Interface `Catalog`, `LocalCatalog` (itens demo), `RemoteCatalog` (fetch JSON) |
| `internal/store/installer.go` | Baixa e extrai extensões para `~/.config/mini-ide/extensions/<tipo>/<id>/` |
| `internal/ide/store_window.go` | Janela da loja: sidebar de tipos, lista com busca, painel de detalhes + instalar |

## Interface pública (Catalog)

```go
type Catalog interface {
    List(ctx context.Context, t Type) ([]Item, error)
    Search(ctx context.Context, query string) ([]Item, error)
}
```

## Fluxo de instalação

1. Usuário clica "Instalar" no painel de detalhes.
2. `Installer.Install(ctx, item)` é chamado em goroutine.
3. Se `item.DownloadURL == ""`: escreve um `theme.json` starter com a paleta de cores do tema.
4. Se `item.DownloadURL != ""`: baixa ZIP, extrai para `DestDir(item)`.
5. UI atualiza status: "✅ Instalado! Abra 'Extensões' para aplicar."

## Onde fica o catálogo remoto

O `RemoteCatalog` aponta para uma URL configurável.
Enquanto não há backend, o `LocalCatalog` é o fallback transparente.

## Como adicionar novos itens ao catálogo local

Em `internal/store/catalog.go`, função `defaultItems()`:

```go
{
    ID: "community-meu-tema", Name: "Meu Tema", Type: TypeTheme,
    Description: "Descrição do tema.",
    Version: "1.0.0", Author: "Autor",
    Tags: []string{"dark"},
},
```

E em `installer.go`, função `themeColorsByID()`, adicione a paleta:

```go
"community-meu-tema": {
    "background": "#...", "foreground": "#...", ...
},
```

## Como adicionar novo tipo de extensão

1. Adicionar constante em `store/catalog.go`: `TypeLSP Type = "lsp"`
2. Adicionar items em `defaultItems()`.
3. Adicionar opção no `typeRadio` em `store_window.go`.
4. Criar handler de instalação em `installer.go`.

## Proteções de segurança

- `extractZipEntry` verifica path traversal (zip-slip).
- Downloads via `http.Client` com timeout de 30s.
- Nenhum código externo é executado; apenas arquivos são extraídos/escritos.
