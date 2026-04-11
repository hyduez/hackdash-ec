package utils

import (
	"fmt"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mmcdole/gofeed"
)

type RSSItem struct {
	title, link, desc string
}

func (i RSSItem) Title() string       { return i.title }
func (i RSSItem) Description() string { return i.desc }
func (i RSSItem) FilterValue() string { return i.title }

type RSSLoadedMsg struct {
	Items []RSSItem
}

type RSSErrMsg struct {
	Err error
}

var rssFeed = struct {
	name, url string
}{
	name: "El Universo", url: "https://www.eluniverso.com/arc/outboundfeeds/rss-subsection/noticias/economia/?outputType=xml",
}

func FetchRSS() tea.Cmd {
	return func() tea.Msg {
		fp := gofeed.NewParser()
		fp.UserAgent = "Mozilla/5.0 (X11; Linux x86_64; rv:149.0) Gecko/20100101 Firefox/149.0"

		client := &http.Client{Timeout: 10 * time.Second}
		fp.Client = client

		var allItems []RSSItem

		feed, err := fp.ParseURL(rssFeed.url)

		if err != nil {
			return RSSErrMsg{Err: err}
		}

		for _, item := range feed.Items {
			if len(allItems) >= 30 {
				break
			}

			desc := item.Description

			if desc == "" {
				desc = item.Content
			}

			if len(desc) > 200 {
				desc = desc[:187] + "..."
			}

			allItems = append(allItems, RSSItem{
				title: fmt.Sprintf("[%s] %s", rssFeed.name, item.Title),
				link:  item.Link,
				desc:  desc,
			})
		}

		return RSSLoadedMsg{Items: allItems}
	}
}
