package gtfs

import "testing"

func TestPathwaySignTranslationUsesTravelDirection(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon,location_type,parent_station",
			"S,Station,40,-70,1,", "A,Entrance,40,-70,2,S", "B,Platform,40.1,-70.1,0,S").
		add("pathways.txt", "pathway_id,from_stop_id,to_stop_id,pathway_mode,is_bidirectional,signposted_as,reversed_signposted_as",
			"hall,A,B,1,1,To platform,To street").
		add("feed_info.txt", "feed_publisher_name,feed_publisher_url,feed_lang,default_lang", "Transit,https://example.org,mul,en").
		add("translations.txt", "table_name,field_name,language,translation,record_id",
			"pathways,signposted_as,fr,Vers le quai,hall", "pathways,reversed_signposted_as,fr,Vers la rue,hall",
			"pathways,signposted_as,en,Platform entrance,hall").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	translator := NewTranslator(feed.Translations)
	a, b := &feed.Stops[1], &feed.Stops[2]
	forward, forwardOK := feed.PathwayRoute(a, b, nil)
	reverse, reverseOK := feed.PathwayRoute(b, a, nil)
	if !forwardOK || !reverseOK || len(forward) != 1 || len(reverse) != 1 {
		t.Fatalf("missing station path: %v, %v", forward, reverse)
	}
	if got := forward[0].LocalizedSign(translator, "en", "fr-CA"); got != "Vers le quai" {
		t.Errorf("forward sign = %q, want Vers le quai", got)
	}
	if got := reverse[0].LocalizedSign(translator, "en", "fr-CA"); got != "Vers la rue" {
		t.Errorf("reverse sign = %q, want Vers la rue", got)
	}
	if got := forward[0].LocalizedSign(translator, "en", "de"); got != "Platform entrance" {
		t.Errorf("default sign = %q, want Platform entrance", got)
	}
	if got := reverse[0].LocalizedSign(translator, "en", "de"); got != "To street" {
		t.Errorf("original sign = %q, want To street", got)
	}
}
