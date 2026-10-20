package docs

import (
	"encoding/json"
	"gopkg.in/yaml.v3"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestTimingSchemaConsistency(t *testing.T) {
	var published, served, yamlDoc map[string]any
	b, err := os.ReadFile("swagger.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &published); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal([]byte(SwaggerInfo.ReadDoc()), &served); err != nil {
		t.Fatal(err)
	}
	b, err = os.ReadFile("swagger.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = yaml.Unmarshal(b, &yamlDoc); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(published["definitions"], served["definitions"]) || !reflect.DeepEqual(published["definitions"], yamlDoc["definitions"]) {
		t.Fatal("generated API model schemas disagree")
	}
	defs := published["definitions"].(map[string]any)
	elapsed := map[string]bool{"timeSecs": true, "killedAtSecs": true, "shotTimeSecs": true, "hitTimeSecs": true, "traderTimeSecs": true, "tradedTimeSecs": true, "windowSecs": true, "startSecs": true, "endSecs": true}
	count := 0
	for name, v := range defs {
		if !strings.HasPrefix(name, "analysis.") {
			continue
		}
		props, _ := v.(map[string]any)["properties"].(map[string]any)
		for field, p := range props {
			if !elapsed[field] {
				continue
			}
			count++
			if p.(map[string]any)["x-nullable"] != true {
				t.Fatalf("%s.%s must allow null", name, field)
			}
		}
	}
	if count < 20 {
		t.Fatal("unexpectedly few nullable timing fields", count)
	}
	if defs["analysis.TimingQuality"] == nil {
		t.Fatal("missing timing provenance schema")
	}
	for _, name := range []string{"analysis.GameEvent", "analysis.LibraryShotEntry", "analysis.OperatorSwapEvent"} {
		if defs[name].(map[string]any)["properties"].(map[string]any)["rawCountdownSecs"] == nil {
			t.Fatal("missing raw countdown schema", name)
		}
	}
}
