package parseapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestEmojiVariantEncodings(t *testing.T) {
	var choices []EmojiVariant
	if err := json.Unmarshal([]byte(`[{"emoji":"🤝🏻","tones":["light"],"unicode":"1F91D 1F3FB","hex":"1F91D-1F3FB"},{"emoji":"🫱🏻‍🫲🏿","tones":["light","dark"]}]`), &choices); err != nil {
		t.Fatal(err)
	}
	if choices[0].Unicode == nil || *choices[0].Unicode != "1F91D 1F3FB" || choices[0].Hex == nil || *choices[0].Hex != "1F91D-1F3FB" || choices[1].Unicode != nil || choices[1].Hex != nil {
		t.Fatal(choices)
	}
}

func TestEmojiCatalogFiltersAndBody(t *testing.T) {
	ctx := context.Background()
	c, call := newTestClient(t, okJSON(`{"q":"","emojis":[],"total":0,"next_offset":null}`))
	include := false
	offset := 2
	_, err := c.EmojiSearch(ctx, "face", EmojiSearchOptions{Category: "Smileys & Emotion", Version: "17.0", MaxVersion: "18.0", IncludeSkinTones: &include, Offset: &offset})
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{"q": {"face"}, "category": {"Smileys & Emotion"}, "version": {"17.0"}, "max_version": {"18.0"}, "include_skin_tones": {"false"}, "offset": {"2"}}
	got, _ := url.ParseQuery(call.rawQry)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("params: %v", got)
	}
	zero := 0
	_, err = c.EmojiBrowse(ctx, EmojiBrowseOptions{IncludeSkinTones: &include, Offset: &zero})
	if err != nil || call.rawQry != "include_skin_tones=false&offset=0" {
		t.Fatal(err, call.rawQry)
	}
	_, err = c.EmojiCategories(ctx)
	if err != nil || call.path != "/emoji/categories" || call.rawQry != "" {
		t.Fatal(err, call)
	}
	_, err = c.Emoji(ctx, ":cat:", EmojiOptions{ShortcodeSource: "github"})
	if err != nil || call.rawQry != "shortcode_source=github" {
		t.Fatal(err, call)
	}
	c, _ = newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/emoji/parse" || r.URL.Query().Has("deep") || r.URL.Query().Get("lang") != "fr" {
			t.Fatalf("bad parse request: %v", r)
		}
		if r.URL.Query().Get("text") != "x 👍🏿 👍🏿" || r.ContentLength != 0 { t.Fatal("GET parse must encode text in the query") }
		okJSON(`{"emojis":[{"emoji":"👍🏿","name":"thumbs up","shortcodes":[],"category":null,"positions":[{"start":2,"end":6},{"start":7,"end":11}],"base":"👍","variants":[{"emoji":"👍🏿","tones":["dark"]}],"shortcode_sources":{"cldr":[],"github":[],"slack":[],"discord":[]}}]}`)(w, r)
	})
	parsed, err := c.EmojiParse(ctx, "x 👍🏿 👍🏿", EmojiParseOptions{Deep: true, Lang: "fr"})
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Emojis) != 1 || len(parsed.Emojis[0].Positions) != 2 || parsed.Emojis[0].Positions[1].End != 11 || *parsed.Emojis[0].Base != "👍" || parsed.Emojis[0].Variants[0].Tones[0] != "dark" {
		t.Fatalf("lost parse result: %#v", parsed)
	}
}

func TestEmojiOldResponseCompatibility(t *testing.T) {
	for _, body := range []string{`{"emoji":"😀","name":"face","shortcodes":[]}`, `{"emoji":"😀","name":"face","shortcodes":[]}`, `{"emoji":"😀","name":"face","shortcodes":[],"base":null,"variants":null,"shortcode_sources":null}`} {
		var out Emoji
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatal(err)
		}
		if out.Base != nil || out.Variants != nil {
			t.Fatal("changed old nullable data")
		}
	}
}

func TestEmojiPrivateConversion(t *testing.T) {
	c, call := newTestClient(t, okJSON(`{"text":"🚀","unresolved":[]}`))
	result, err := c.EmojiConvert(context.Background(), ":rocket:", "to_emoji", "github")
	if err != nil || result.Text != "🚀" || call.path != "/emoji/convert" {
		t.Fatal(err, result, call)
	}
}

func TestEmojiDownloadMetadataAndArtwork(t *testing.T) {
	body, err := os.ReadFile("testdata/emoji-catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var bundle EmojiCatalog
	if err := json.Unmarshal(body, &bundle); err != nil {
		t.Fatal(err)
	}
	c, call := newTestClient(t, okJSON(string(body)))
	result, err := c.EmojiCatalog(context.Background())
	if err != nil || call.path != "/emoji/catalog" || call.rawQry != "" {
		t.Fatal(err, call)
	}
	no := false
	_, err = c.EmojiCatalog(context.Background(), EmojiCatalogOptions{ IncludeSkinTones: &no, MaxVersion: "17.0"})
	if err != nil || call.rawQry != "include_skin_tones=false&max_version=17.0" {
		t.Fatal(err, call)
	}
	if result.Forms["❤"] != "❤️" || result.Shortcodes["github"]["heart"][0] != "❤️" || len(result.Emojis[0].Artwork) != 0 {
		t.Fatalf("lost export metadata: %#v", result)
	}
	if result.Scope == nil || result.Total != 1 || !result.Scope.CompleteInventory {
		t.Fatalf("lost export scope: %#v", result.Scope)
	}
	if result.Search == nil || result.Localization.ResolvedLocale == nil || *result.Localization.ResolvedLocale != "fr" || result.Search.Native["❤️"].Keywords[0] != "love" {
		t.Fatalf("lost native search facts: %#v", result.Search)
	}
	metadataJSON, _ := json.Marshal(bundle)
	c, call = newTestClient(t, okJSON(string(metadataJSON)))
	metadata, err := c.EmojiCatalog(context.Background())
	if err != nil || call.path != "/emoji/catalog" || call.rawQry != "" || metadata.Metadata.Total != 1 || metadata.Metadata.Sources[0].SourceURL != "https://unicode.org/emoji" || metadata.Metadata.Notices[0].Notice != "Full source notice" {
		t.Fatal(err, metadata)
	}
	if _, err = c.EmojiCatalog(context.Background(), EmojiCatalogOptions{}, EmojiCatalogOptions{}); err == nil {
		t.Fatal("multiple catalog options accepted")
	}
}

func TestEmojiActualArtwork(t *testing.T) {
	body, err := os.ReadFile("testdata/emoji-artwork.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Metadata EmojiMetadata `json:"metadata"`
		Emoji    Emoji         `json:"emoji"`
	}
	if err = json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Metadata.ArtworkSources) != 3 || len(fixture.Emoji.Artwork) != 3 {
		t.Fatal("lost rendering facts")
	}
	if *fixture.Emoji.Artwork["openmoji"].SVG != "https://cdn.parseapi.com/emoji/openmoji/17.0.0/1f680.svg" || fixture.Emoji.Artwork["openmoji"].PNG["72"] != "https://cdn.parseapi.com/emoji/openmoji/17.0.0/72/1f680.png" {
		t.Fatal("lost keyed artwork URLs")
	}
	if len(fixture.Metadata.ArtworkSources[0].Notices) == 0 {
		t.Fatal("lost licence notice links")
	}
}


func TestEmojiLongTextPostAndEmptyTextGet(t *testing.T) {
 text := strings.Repeat("🚀", 8000)
 for _, input := range []string{text,""} {
  calls:=0
  c,_:=newTestClient(t,func(w http.ResponseWriter,r *http.Request){
   calls++
   if input=="" {if r.Method!="GET" || !r.URL.Query().Has("text") {t.Errorf("empty text lost: %s %s",r.Method,r.URL)}} else {
    var body map[string]string
    if err:=json.NewDecoder(r.Body).Decode(&body);err!=nil{t.Fatal(err)}
    if r.Method!="POST" || body["text"]!=input || r.URL.Query().Has("text") {t.Error("long text was not preserved as one POST")}
   }
   okJSON(`{"emojis":[]}`)(w,r)
  })
  if _,err:=c.EmojiParse(context.Background(),input,EmojiParseOptions{});err!=nil{t.Fatal(err)}
  if calls!=1{t.Errorf("expected1request,got%d",calls)}
 }
}

func TestEmojiParseMeasuresTheTransmittedURL(t *testing.T) {
	client, call := newTestClient(t, okJSON(`{"emojis":[]}`))
	text := strings.Repeat("a", 8000-len(client.baseURL+"/emoji/parse?text="))
	for _, deep := range []bool{false, true} {
		_, err := client.EmojiParse(context.Background(), text, EmojiParseOptions{Deep: deep})
		if err != nil || call.method != http.MethodGet || call.rawQry != "text="+text {
			t.Fatalf("expected a GET at the URL limit (deep=%v), got %s, %v", deep, call.method, err)
		}
	}
}
