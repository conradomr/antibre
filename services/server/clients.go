// API de clientes: lê a base importada do Field Control (tabelas clientes e ordens).
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const (
	defaultClientsPage = 50
	maxClientsLimit    = 200
)

type ClientSummary struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	City          string `json:"city"`
	State         string `json:"state"`
	LastService   string `json:"lastService"`
	TotalServices int    `json:"totalServices"`
	BudgetsCount  int    `json:"budgetsCount"`
}

type ClientDetail struct {
	ClientSummary
	PhonesAlt            string  `json:"phonesAlt"`
	Email                string  `json:"email"`
	EmailsAlt            string  `json:"emailsAlt"`
	CPF                  string  `json:"cpf"`
	Notes                string  `json:"notes"`
	Address              string  `json:"address"`
	Neighborhood         string  `json:"neighborhood"`
	CEP                  string  `json:"cep"`
	AddressesAlt         string  `json:"addressesAlt"`
	FirstService         string  `json:"firstService"`
	Origin               string  `json:"origin"`
	MergedRecords        int     `json:"mergedRecords"`
	BudgetsValue         float64 `json:"budgetsValue"`
	BudgetsApproved      int     `json:"budgetsApproved"`
	BudgetsApprovedValue float64 `json:"budgetsApprovedValue"`
}

type ClientOrder struct {
	ID            string  `json:"id"`
	Type          string  `json:"type"`
	Status        string  `json:"status"`
	FirstActivity string  `json:"firstActivity"`
	LastActivity  string  `json:"lastActivity"`
	Conclusion    string  `json:"conclusion"`
	Activities    int     `json:"activities"`
	Done          int     `json:"done"`
	Budgets       int     `json:"budgets"`
	BudgetsValue  float64 `json:"budgetsValue"`
}

type ClientActivity struct {
	ID          string  `json:"id"`
	OS          string  `json:"os"`
	Date        string  `json:"date"`
	Time        string  `json:"time"`
	Status      string  `json:"status"`
	Employee    string  `json:"employee"`
	Task        string  `json:"task"`
	Description string  `json:"description"`
	Minutes     float64 `json:"minutes"`
	Rating      float64 `json:"rating"`
}

type ClientEquipment struct {
	OS     string `json:"os"`
	Type   string `json:"type"`
	Brand  string `json:"brand"`
	Model  string `json:"model"`
	Serial string `json:"serial"`
	Notes  string `json:"notes"`
}

type ClientContact struct {
	OS    string `json:"os"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type ClientComment struct {
	OS      string `json:"os"`
	Comment string `json:"comment"`
	Author  string `json:"author"`
	Role    string `json:"role"`
	Date    string `json:"date"`
}

type ClientBudget struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Value      float64 `json:"value"`
	Items      int     `json:"items"`
	CreatedAt  string  `json:"createdAt"`
	ExpiresAt  string  `json:"expiresAt"`
	ApprovedAt string  `json:"approvedAt"`
	OSNumber   string  `json:"osNumber"`
}

// ClientProfile reúne tudo do cliente: cadastro, OS, atividades, equipamentos,
// contatos, comentários e orçamentos.
type ClientProfile struct {
	Client        ClientDetail      `json:"client"`
	Orders        []ClientOrder     `json:"orders"`
	ActivityTotal int               `json:"activityTotal"`
	Activities    []ClientActivity  `json:"activities"`
	Equipment     []ClientEquipment `json:"equipment"`
	Contacts      []ClientContact   `json:"contacts"`
	Comments      []ClientComment   `json:"comments"`
	Budgets       []ClientBudget    `json:"budgets"`
}

// clientFilter reúne os critérios de busca e filtro da listagem.
type clientFilter struct {
	Query  string
	City   string
	Budget string // "", "any" (tem orçamento), "approved" (tem aprovado)
	Sort   string // "", "recent" (último serviço)
}

// accentPairs mapeia acentos para ASCII; vale para o SQL (replace) e para a
// normalização da busca em Go. O LIKE do SQLite não ignora acentos.
var accentPairs = [][2]rune{
	{'á', 'a'}, {'à', 'a'}, {'â', 'a'}, {'ã', 'a'}, {'ä', 'a'},
	{'é', 'e'}, {'è', 'e'}, {'ê', 'e'}, {'ë', 'e'},
	{'í', 'i'}, {'ì', 'i'}, {'î', 'i'}, {'ï', 'i'},
	{'ó', 'o'}, {'ò', 'o'}, {'ô', 'o'}, {'õ', 'o'}, {'ö', 'o'},
	{'ú', 'u'}, {'ù', 'u'}, {'û', 'u'}, {'ü', 'u'},
	{'ç', 'c'}, {'ñ', 'n'},
	{'Á', 'a'}, {'À', 'a'}, {'Â', 'a'}, {'Ã', 'a'}, {'Ä', 'a'},
	{'É', 'e'}, {'È', 'e'}, {'Ê', 'e'}, {'Ë', 'e'},
	{'Í', 'i'}, {'Ì', 'i'}, {'Î', 'i'}, {'Ï', 'i'},
	{'Ó', 'o'}, {'Ò', 'o'}, {'Ô', 'o'}, {'Õ', 'o'}, {'Ö', 'o'},
	{'Ú', 'u'}, {'Ù', 'u'}, {'Û', 'u'}, {'Ü', 'u'},
	{'Ç', 'c'}, {'Ñ', 'n'},
}

var accentMap = func() map[rune]rune {
	mapped := make(map[rune]rune, len(accentPairs))
	for _, pair := range accentPairs {
		mapped[pair[0]] = pair[1]
	}
	return mapped
}()

// normalizeText deixa a busca em minúsculas e sem acentos, como o SQL faz com os campos.
func normalizeText(value string) string {
	var builder strings.Builder
	for _, char := range strings.ToLower(value) {
		if mapped, ok := accentMap[char]; ok {
			builder.WriteRune(mapped)
		} else {
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

func digitsOnly(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if char >= '0' && char <= '9' {
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

// normalizedSQL devolve a expressão SQL em minúsculas e sem acentos.
func normalizedSQL(expression string) string {
	result := expression
	for _, pair := range accentPairs {
		result = fmt.Sprintf(`replace(%s, '%c', '%c')`, result, pair[0], pair[1])
	}
	return "lower(" + result + ")"
}

// digitsSQL remove separadores comuns (telefone e CPF formatados).
func digitsSQL(expression string) string {
	result := expression
	for _, char := range []string{" ", "-", "(", ")", "+", ".", "/", ","} {
		result = fmt.Sprintf(`replace(%s, '%s', '')`, result, char)
	}
	return result
}

const (
	// busca textual casa com a identidade do cliente; endereço/cidade ficam
	// de fora (a cidade tem filtro próprio no select)
	searchTextFields = `COALESCE(nome, '') || ' ' || COALESCE(email, '') || ' ' || COALESCE(emails_alt, '')`
	searchDigitFields = `COALESCE(telefone, '') || ' ' || COALESCE(telefones_alt, '') ||
		' ' || COALESCE(cpf, '')`
)

func (f clientFilter) where() (string, []any) {
	textPattern := "%" + escapeLike(normalizeText(f.Query)) + "%"
	condition := normalizedSQL(searchTextFields) + ` LIKE ? ESCAPE '\'`
	args := []any{textPattern}

	// busca por telefone/CPF/CEP funciona com ou sem pontuação
	if digits := digitsOnly(f.Query); len(digits) >= 3 {
		condition = `(` + condition + ` OR ` + digitsSQL(searchDigitFields) + ` LIKE ? ESCAPE '\')`
		args = append(args, "%"+digits+"%")
	}

	conditions := []string{condition}
	if f.City != "" {
		conditions = append(conditions, `cidade = ?`)
		args = append(args, f.City)
	}
	switch f.Budget {
	case "approved":
		conditions = append(conditions, `COALESCE(orcamentos_aprovados, 0) > 0`)
	case "any":
		conditions = append(conditions, `COALESCE(orcamentos_count, 0) > 0`)
	}
	return strings.Join(conditions, " AND "), args
}

func (f clientFilter) orderBy() (string, []any) {
	if f.Query == "" {
		if f.Sort == "recent" {
			// serviços sem data ('' vazio) ficam no fim
			return `ultimo_servico DESC, nome COLLATE NOCASE, id`, nil
		}
		return `nome COLLATE NOCASE, id`, nil
	}

	// Com busca: primeiro quem tem o termo no nome (prefixo antes de
	// "contém"), depois telefone/e-mail/CPF, e por fim quem casou apenas em
	// endereço/cidade/bairro.
	escaped := escapeLike(normalizeText(f.Query))
	nameExpr := normalizedSQL(`COALESCE(nome, '')`)
	contactExpr := normalizedSQL(`COALESCE(telefone, '') || ' ' || COALESCE(telefones_alt, '') ||
		' ' || COALESCE(email, '') || ' ' || COALESCE(emails_alt, '') || ' ' || COALESCE(cpf, '')`)
	relevance := `CASE
		WHEN ` + nameExpr + ` LIKE ? ESCAPE '\' THEN 0
		WHEN ` + nameExpr + ` LIKE ? ESCAPE '\' THEN 1
		WHEN ` + contactExpr + ` LIKE ? ESCAPE '\' THEN 2
		ELSE 3 END`
	args := []any{escaped + "%", "%" + escaped + "%", "%" + escaped + "%"}

	if f.Sort == "recent" {
		return relevance + `, ultimo_servico DESC, nome COLLATE NOCASE, id`, args
	}
	return relevance + `, nome COLLATE NOCASE, id`, args
}

// escapeLike protege o curinga do LIKE em valores digitados pelo usuário.
func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func (a *App) listClients(ctx context.Context, filter clientFilter, limit, offset int) ([]ClientSummary, error) {
	where, args := filter.where()
	orderBy, orderArgs := filter.orderBy()
	args = append(args, orderArgs...)
	args = append(args, limit, offset)
	rows, err := a.db.QueryContext(ctx, `
SELECT id, nome, COALESCE(telefone, ''), COALESCE(cidade, ''), COALESCE(estado, ''),
       COALESCE(ultimo_servico, ''), COALESCE(total_servicos_fonte, 0), COALESCE(orcamentos_count, 0)
FROM clientes WHERE `+where+`
ORDER BY `+orderBy+`
LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	clients := make([]ClientSummary, 0, limit)
	for rows.Next() {
		var client ClientSummary
		if err := rows.Scan(&client.ID, &client.Name, &client.Phone, &client.City, &client.State,
			&client.LastService, &client.TotalServices, &client.BudgetsCount); err != nil {
			return nil, err
		}
		clients = append(clients, client)
	}
	return clients, rows.Err()
}

func (a *App) countClients(ctx context.Context, filter clientFilter) (int, error) {
	where, args := filter.where()
	var total int
	err := a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM clientes WHERE `+where, args...).Scan(&total)
	return total, err
}

type namedCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// clientFilterOptions alimenta os selects de filtro da página.
type clientFilterOptions struct {
	Total        int          `json:"total"`
	WithBudgets  int          `json:"withBudgets"`
	WithApproved int          `json:"withApproved"`
	Cities       []namedCount `json:"cities"`
}

func (a *App) clientFilters(ctx context.Context) (clientFilterOptions, error) {
	var options clientFilterOptions
	err := a.db.QueryRowContext(ctx, `
SELECT COUNT(*), COALESCE(SUM(orcamentos_count > 0), 0), COALESCE(SUM(orcamentos_aprovados > 0), 0)
FROM clientes`).Scan(&options.Total, &options.WithBudgets, &options.WithApproved)
	if err != nil {
		return options, err
	}

	rows, err := a.db.QueryContext(ctx, `
SELECT cidade, COUNT(*) FROM clientes WHERE cidade <> ''
GROUP BY cidade ORDER BY COUNT(*) DESC, cidade`)
	if err != nil {
		return options, err
	}
	defer rows.Close()

	options.Cities = make([]namedCount, 0)
	for rows.Next() {
		var city namedCount
		if err := rows.Scan(&city.Name, &city.Count); err != nil {
			return options, err
		}
		options.Cities = append(options.Cities, city)
	}
	return options, rows.Err()
}

func (a *App) getClient(ctx context.Context, id string) (ClientDetail, bool, error) {
	var client ClientDetail
	err := a.db.QueryRowContext(ctx, `
SELECT id, nome, COALESCE(telefone, ''), COALESCE(cidade, ''), COALESCE(estado, ''),
       COALESCE(ultimo_servico, ''), COALESCE(total_servicos_fonte, 0), COALESCE(orcamentos_count, 0),
       COALESCE(telefones_alt, ''), COALESCE(email, ''), COALESCE(emails_alt, ''), COALESCE(cpf, ''),
       COALESCE(notas, ''), COALESCE(endereco, ''), COALESCE(bairro, ''), COALESCE(cep, ''),
       COALESCE(enderecos_alt, ''), COALESCE(primeiro_servico, ''), COALESCE(origem, ''),
       COALESCE(registros_unificados, 0),
       COALESCE(orcamentos_valor, 0), COALESCE(orcamentos_aprovados, 0), COALESCE(orcamentos_aprovados_valor, 0)
FROM clientes WHERE id = ?`, id).Scan(
		&client.ID, &client.Name, &client.Phone, &client.City, &client.State,
		&client.LastService, &client.TotalServices, &client.BudgetsCount,
		&client.PhonesAlt, &client.Email, &client.EmailsAlt, &client.CPF,
		&client.Notes, &client.Address, &client.Neighborhood, &client.CEP,
		&client.AddressesAlt, &client.FirstService, &client.Origin,
		&client.MergedRecords,
		&client.BudgetsValue, &client.BudgetsApproved, &client.BudgetsApprovedValue)
	if errors.Is(err, sql.ErrNoRows) {
		return ClientDetail{}, false, nil
	}
	if err != nil {
		return ClientDetail{}, false, err
	}
	return client, true, nil
}

func (a *App) listClientOrders(ctx context.Context, clientID string) ([]ClientOrder, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, COALESCE(tipo_os, ''), COALESCE(status, ''),
       COALESCE(primeira_atividade, ''), COALESCE(ultima_atividade, ''), COALESCE(data_conclusao, ''),
       COALESCE(total_atividades, 0), COALESCE(total_concluidas, 0),
       COALESCE(total_orcamentos, 0), COALESCE(orcamentos_valor, 0)
FROM ordens WHERE cliente_id = ?
ORDER BY COALESCE(NULLIF(ultima_atividade, ''), primeira_atividade) DESC, id DESC`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]ClientOrder, 0)
	for rows.Next() {
		var order ClientOrder
		if err := rows.Scan(&order.ID, &order.Type, &order.Status,
			&order.FirstActivity, &order.LastActivity, &order.Conclusion,
			&order.Activities, &order.Done, &order.Budgets, &order.BudgetsValue); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

const maxClientActivities = 100

func (a *App) listClientActivities(ctx context.Context, clientID string, limit int) ([]ClientActivity, int, error) {
	var total int
	if err := a.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM atividades a JOIN ordens o ON o.id = a.os_id WHERE o.cliente_id = ?`,
		clientID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := a.db.QueryContext(ctx, `
SELECT a.id, COALESCE(a.os_id, ''), COALESCE(a.data, ''), COALESCE(a.hora, ''), COALESCE(a.status, ''),
       COALESCE(a.funcionario, ''), COALESCE(a.tarefa, ''), COALESCE(a.descricao, ''),
       COALESCE(a.duracao_min, 0), COALESCE(a.avaliacao, 0)
FROM atividades a JOIN ordens o ON o.id = a.os_id
WHERE o.cliente_id = ?
ORDER BY a.data DESC, a.hora DESC LIMIT ?`, clientID, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	activities := make([]ClientActivity, 0)
	for rows.Next() {
		var activity ClientActivity
		if err := rows.Scan(&activity.ID, &activity.OS, &activity.Date, &activity.Time, &activity.Status,
			&activity.Employee, &activity.Task, &activity.Description,
			&activity.Minutes, &activity.Rating); err != nil {
			return nil, 0, err
		}
		activities = append(activities, activity)
	}
	return activities, total, rows.Err()
}

func (a *App) listClientEquipment(ctx context.Context, clientID string) ([]ClientEquipment, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT COALESCE(os_id, ''), COALESCE(tipo, ''), COALESCE(marca, ''), COALESCE(modelo, ''),
       COALESCE(numero_serie, ''), COALESCE(notas, '')
FROM equipamentos WHERE cliente_id = ?
ORDER BY adicionado_em DESC, id DESC`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	equipment := make([]ClientEquipment, 0)
	for rows.Next() {
		var item ClientEquipment
		if err := rows.Scan(&item.OS, &item.Type, &item.Brand, &item.Model, &item.Serial, &item.Notes); err != nil {
			return nil, err
		}
		equipment = append(equipment, item)
	}
	return equipment, rows.Err()
}

func (a *App) listClientContacts(ctx context.Context, clientID string) ([]ClientContact, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT COALESCE(c.os_id, ''), COALESCE(c.nome, ''), COALESCE(c.tipo, ''),
       COALESCE(c.telefone, ''), COALESCE(c.email, '')
FROM contatos c JOIN ordens o ON o.id = c.os_id
WHERE o.cliente_id = ?
ORDER BY c.criado_em DESC, c.id DESC`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	contacts := make([]ClientContact, 0)
	for rows.Next() {
		var contact ClientContact
		if err := rows.Scan(&contact.OS, &contact.Name, &contact.Kind, &contact.Phone, &contact.Email); err != nil {
			return nil, err
		}
		contacts = append(contacts, contact)
	}
	return contacts, rows.Err()
}

func (a *App) listClientComments(ctx context.Context, clientID string) ([]ClientComment, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT COALESCE(c.os_id, ''), COALESCE(c.comentario, ''), COALESCE(c.autor, ''),
       COALESCE(c.papel, ''), COALESCE(c.data, '')
FROM comentarios c JOIN ordens o ON o.id = c.os_id
WHERE o.cliente_id = ?
ORDER BY c.data DESC, c.id DESC`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make([]ClientComment, 0)
	for rows.Next() {
		var comment ClientComment
		if err := rows.Scan(&comment.OS, &comment.Comment, &comment.Author, &comment.Role, &comment.Date); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func (a *App) listClientBudgets(ctx context.Context, clientID string) ([]ClientBudget, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, COALESCE(nome, ''), COALESCE(status, ''), COALESCE(valor, 0), COALESCE(itens_count, 0),
       COALESCE(criado_em, ''), COALESCE(expira_em, ''), COALESCE(aprovado_em, ''), COALESCE(os_numero, '')
FROM orcamentos WHERE cliente_id = ?
ORDER BY criado_em DESC, id`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgets := make([]ClientBudget, 0)
	for rows.Next() {
		var budget ClientBudget
		if err := rows.Scan(&budget.ID, &budget.Name, &budget.Status, &budget.Value, &budget.Items,
			&budget.CreatedAt, &budget.ExpiresAt, &budget.ApprovedAt, &budget.OSNumber); err != nil {
			return nil, err
		}
		budgets = append(budgets, budget)
	}
	return budgets, rows.Err()
}

// --- handlers ---

func (a *App) handleClientsList(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	filter := clientFilter{
		Query:  strings.TrimSpace(values.Get("q")),
		City:   strings.TrimSpace(values.Get("city")),
		Budget: values.Get("budget"),
		Sort:   values.Get("sort"),
	}

	limit := defaultClientsPage
	if value := values.Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxClientsLimit {
			http.Error(w, "limit inválido", http.StatusBadRequest)
			return
		}
		limit = parsed
	}
	offset := 0
	if value := values.Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			http.Error(w, "offset inválido", http.StatusBadRequest)
			return
		}
		offset = parsed
	}

	total, err := a.countClients(r.Context(), filter)
	if err != nil {
		serverError(w, err)
		return
	}
	clients, err := a.listClients(r.Context(), filter, limit, offset)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"clients": clients, "total": total})
}

func (a *App) handleClientFilters(w http.ResponseWriter, r *http.Request) {
	options, err := a.clientFilters(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}

// handleClientProfile entrega tudo do cliente numa resposta só.
func (a *App) handleClientProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")

	client, found, err := a.getClient(ctx, id)
	if err != nil {
		serverError(w, err)
		return
	}
	if !found {
		http.Error(w, "cliente não encontrado", http.StatusNotFound)
		return
	}

	profile := ClientProfile{Client: client}
	if profile.Orders, err = a.listClientOrders(ctx, id); err != nil {
		serverError(w, err)
		return
	}
	if profile.Activities, profile.ActivityTotal, err = a.listClientActivities(ctx, id, maxClientActivities); err != nil {
		serverError(w, err)
		return
	}
	if profile.Equipment, err = a.listClientEquipment(ctx, id); err != nil {
		serverError(w, err)
		return
	}
	if profile.Contacts, err = a.listClientContacts(ctx, id); err != nil {
		serverError(w, err)
		return
	}
	if profile.Comments, err = a.listClientComments(ctx, id); err != nil {
		serverError(w, err)
		return
	}
	if profile.Budgets, err = a.listClientBudgets(ctx, id); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}
