package orbi

import "testing"

const reservationFixture = `
<table id="address_reser_table" class="tbWhite">
  <thead><tr><th>#</th><th>IP Address</th><th>Device Name</th><th>MAC Address</th></tr></thead>
  <tbody>
	<tr><td><input type="radio" name="ruleSelect" id="address_select1" value="0" onClick="chgSel(0);"></td><td><span class="thead">1</span></td><td><span class="ttext">10.0.0.3</span></td><td><span class="ttext">Sat-Dining</span></td><td><span class="ttext">AABBCCDDEEFF</span></td></tr>
	<tr><td><input type="radio" name="ruleSelect" id="address_select2" value="1" onClick="chgSel(1);"></td><td><span class="thead">2</span></td><td><span class="ttext">10.0.0.7</span></td><td><span class="ttext">Garage&#32;Main</span></td><td><span class="ttext">11:22:33:44:55:66</span></td></tr>
  </tbody>
</table>
<!-- a decoy ttext span outside the table that must not be parsed -->
<span class="ttext">should-not-appear</span>`

func TestParseReservations(t *testing.T) {
	got, err := parseReservations(reservationFixture)
	if err != nil {
		t.Fatalf("parseReservations: %v", err)
	}
	want := []Reservation{
		{Index: 0, IP: "10.0.0.3", Name: "Sat-Dining", MAC: "AA:BB:CC:DD:EE:FF"},
		{Index: 1, IP: "10.0.0.7", Name: "Garage Main", MAC: "11:22:33:44:55:66"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d reservations, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseReservationsEmpty(t *testing.T) {
	got, err := parseReservations(`<table id="address_reser_table"><tbody></tbody></table>`)
	if err != nil {
		t.Fatalf("parseReservations: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected no reservations, got %+v", got)
	}
}
