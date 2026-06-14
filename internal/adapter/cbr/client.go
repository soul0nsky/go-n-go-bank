// Package cbr - SOAP-клиент Центрального банка РФ (реализует port.RateProvider).
// Запрашивает ключевую ставку через DailyInfoWebServ, парсит XML через beevik/etree.
package cbr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
)

const endpoint = "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"

// Client возвращает ставку без маржи банка (маржу добавляет кредитный сервис).
type Client struct {
	http *http.Client
}

func New(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &Client{http: &http.Client{Timeout: timeout}}
}

func (c *Client) KeyRate(ctx context.Context) (float64, error) {
	body := buildSOAPRequest()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBufferString(body))
	if err != nil {
		return 0, fmt.Errorf("cbr: формирование запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("cbr: запрос ставки: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("cbr: статус %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("cbr: чтение ответа: %w", err)
	}
	return parseKeyRate(raw)
}

// Запрашивает ставки за последние 30 дней.
func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <KeyRate xmlns="http://web.cbr.ru/">
      <fromDate>%s</fromDate>
      <ToDate>%s</ToDate>
    </KeyRate>
  </soap12:Body>
</soap12:Envelope>`, fromDate, toDate)
}

func parseKeyRate(raw []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, fmt.Errorf("cbr: разбор XML: %w", err)
	}
	elements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(elements) == 0 {
		return 0, errors.New("cbr: данные по ставке не найдены")
	}
	// Первый элемент - самая свежая дата (ЦБ отдаёт по убыванию).
	rateElement := elements[0].FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("cbr: тег Rate отсутствует")
	}
	var rate float64
	if _, err := fmt.Sscanf(rateElement.Text(), "%f", &rate); err != nil {
		return 0, fmt.Errorf("cbr: конвертация ставки %q: %w", rateElement.Text(), err)
	}
	return rate, nil
}
