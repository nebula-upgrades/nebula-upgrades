package apt

import "testing"

func TestParseAptList(t *testing.T) {
	input := `Listing...
openssl/stable-security 3.0.13-1~deb12u1 amd64 [upgradable from: 3.0.11-1~deb12u2]
curl/stable 7.88.1-10+deb12u5 amd64 [upgradable from: 7.88.1-10+deb12u4]
`
	got := parseAptList(input)

	if len(got) != 2 {
		t.Fatalf("expected 2 updates, found %d", len(got))
	}
	if got[0].Name != "openssl" || got[0].NewVersion != "3.0.13-1~deb12u1" ||
		got[0].OldVersion != "3.0.11-1~deb12u2" {
		t.Errorf("first update wrong: %+v", got[0])
	}
}

const sampleChangelog = `openssl (3.0.13-1) bookworm-security; urgency=medium

  * Fix CVE-2024-0002.

 -- Maintainer <m@example.org>  Tue, 02 Jan 2024 10:00:00 +0000

openssl (3.0.12-1) bookworm-security; urgency=medium

  * New upstream release.

 -- Maintainer <m@example.org>  Mon, 01 Jan 2024 10:00:00 +0000

openssl (3.0.11-1) bookworm; urgency=low

  * Old stuff.

 -- Maintainer <m@example.org>  Sun, 31 Dec 2023 10:00:00 +0000
`

func TestParseDebianChangelog(t *testing.T) {
	cl := parseDebianChangelog(sampleChangelog, "3.0.11-1")

	if !cl.Complete {
		t.Errorf("atteso Complete = true")
	}
	if len(cl.Entries) != 2 {
		t.Fatalf("attese 2 voci, trovate %d", len(cl.Entries))
	}
	if cl.Entries[0].Version != "3.0.13-1" || cl.Entries[1].Version != "3.0.12-1" {
		t.Errorf("versioni sbagliate: %+v", cl.Entries)
	}
}

func TestParseDebianChangelogVersionNotFound(t *testing.T) {
	cl := parseDebianChangelog(sampleChangelog, "9.9.9-1")

	if cl.Complete {
		t.Errorf("atteso Complete = false")
	}
	if len(cl.Entries) != 1 || cl.Entries[0].Version != "3.0.13-1" {
		t.Errorf("attesa solo l'ultima voce: %+v", cl.Entries)
	}
}
