// msgstring adds to a msgstringtable.csv the messages that the 2026 client uses and the 2025 table does not have: the
// client shows "NO MSG" for each of them (the item tooltip is MSI_EA2_STR). Rows that exist are kept as they are.
//
//	go run . <in.csv> <out.csv>
//
// A row is base64(name),base64(text); the client looks a message up by its name, so the new ones go at the end.
package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// derived messages: the "_STR" ones are an older message whose number now comes as text ("1,000"), so %d becomes %s.
var derived = []struct{ name, text string }{
	{"MSI_EA_STR", "%s ea."},
	{"MSI_EA2_STR", "%s: %s ea."},
	{"MSI_EA3_STR", "%s %s: %s"},
	{"MSI_EA5_STR", "%s [%d Option] : %s Quantity"},
	{"MSI_EA7_STR", "%s [%d ea.] %s ea."},
	{"MSI_EA9_STR", "%s [%d ea.] %s %s %s -> %s %s"},
	{"MSI_EA10_STR", "%s [%d ea.] %s %s %s %s"},
	{"MSI_EA11_STR", "%s [%d ea.] %s -> %s %s"},
	{"MSI_POINT_SHOP_STR", "[%s]'s Silver Poring Coins: %s"},
	{"MSI_POINT_SHOP2_STR", " "},
	{"MSI_TOTAL_NEED_MONEY_STR", "Total: %s z"},
	{"MSI_LAPINE_FAIL_NOT_ENOUGH_ITEM_COUNT_STR", "Required material %s ea."},
	{"MSI_GET_ITEM_STR", "You got %s (%s)."},
	{"MSI_ITEM_IS_SOLD_STR", "%s %s sold."},
	{"MSI_EA_OBTAIN_STR", " - %s obtained."},
	{"MSI_BARGAINSALE_CASHSHOP_CHECK_COUNT_MSG_STR", "Item stock is limited. You can only buy %s items."},
	{"MSI_CAN_BUY_ITEM_NUM_STR", "Can purchase upto %s pieces of the same item at a time."},
	{"MSI_LIMIT_SELL_ITEM_STR", "It is not possible to purchase the same item more than %s pieces at a time"},
	{"MSI_LIMIT_BUY_ITEM2_STR", "It is not possible to purchase the same item more than %s pieces at a time"},
	{"MSI_BUYINGSTORE_MYSHOPWND_ITEMINFO_STR", "Buying %s for %s Zeny. Amount: %s."},
	{"MSI_ACCOUNT_LIMITED_SALE_ITEM_LIMIT_NUM_STR", "Limit: %s"},
	{"MSI_BARTERITEM_NAME_COUNT_STR", "%s %s ea"},
	{"MSI_LIMIT_HAVE_ITEM_CNT_STR", "You can have up to %s of the same item."},
	{"MSI_EXCHANGE_ITEM_CNT_STR", "Up to %s items can be exchanged at once."},
	{"MSI_BUY_RECONFIRM1_2019_STR", "Are you sure you want to purchase the item? %s cash will be deducted when purchasing."},
	{"MSI_BUY_RECONFIRM2_2019_STR", "Are you sure you want to purchase the item? Regular %s Cash and free %s Cash will be deducted when purchasing."},
}

// added messages are new in 2026. The skill ones follow the Korean table of data_2026-03-04.grf.
var added = []struct{ name, text string }{
	{"MSI_PREVIEW_EQUIP_SIT", "Sit"},
	{"MSI_RESULT_FAIL_CANNOT_LOGIN", "Unable to log in."},
	{"MSI_QUESTERASE_GIVEUP", "Do you want to give up this quest?"},
	{"MSI_QUESTERASE_DELETE", "Do you want to delete this quest?"},
	{"MSI_QUESTERASE_SUCCESS", "Quest removed: %s"},
	{"MSI_QUESTERASE_FAIL", "The quest could not be removed: %s"},
	{"MSI_QUESTERASE_TIME_FAIL", "The quest cannot be removed yet: %s"},
	{"MSI_PRIVATE_AIRPLANE_NEED_LEVEL", "Your level is too low for this destination. Required level: %d"},
	{"MSI_PRIVATE_AIRPLANE_NEED_CLEAR_QUEST", "You have not completed the quest required for this destination."},
	{"MSI_PRIVATE_AIRPLANE_NEED_LEVEL_AND_QUEST", "This destination requires level %d and a completed quest."},
	{"MSI_PRIVATE_AIRPLANE_NEED_HAVE_ITEM", "You do not have the item required for this destination."},
	{"MSI_DR_WEREWOLF_ON", "Werewolf form: HP is increased."},
	{"MSI_DR_WEREWOLF_OFF", "Werewolf form has ended."},
	{"MSI_DR_ENRAGE_WOLF_ON", "Melee physical damage is increased."},
	{"MSI_DR_ENRAGE_WOLF_OFF", "Enrage: Werewolf has ended."},
	{"MSI_DR_BLOOD_HOWLING_ON", "STR, LUK and HIT are increased."},
	{"MSI_DR_BLOOD_HOWLING_OFF", "Blood Howling has ended."},
	{"MSI_DR_WERERAPTOR_ON", "Wereraptor form: movement speed is increased."},
	{"MSI_DR_WERERAPTOR_OFF", "Wereraptor form has ended."},
	{"MSI_DR_ENRAGE_RAPTOR_ON", "Ranged physical damage is increased."},
	{"MSI_DR_ENRAGE_RAPTOR_OFF", "Enrage: Wereraptor has ended."},
	{"MSI_DR_PREENING_ON", "AGI, DEX and FLEE are increased."},
	{"MSI_DR_PREENING_OFF", "Preening has ended."},
	{"MSI_DR_TRUTH_OF_EARTH_ON", "Truth of Earth is active."},
	{"MSI_DR_TRUTH_OF_EARTH_OFF", "Truth of Earth has ended."},
	{"MSI_DR_TRUTH_OF_WIND_ON", "Truth of Wind is active."},
	{"MSI_DR_TRUTH_OF_WIND_OFF", "Truth of Wind has ended."},
	{"MSI_DR_TRUTH_OF_ICE_ON", "Truth of Ice is active."},
	{"MSI_DR_TRUTH_OF_ICE_OFF", "Truth of Ice has ended."},
	{"MSI_DR_NATURE_SHIELD_ON", "INT, VIT, DEF and MDEF are increased."},
	{"MSI_DR_NATURE_SHIELD_OFF", "Nature Shield has ended."},
	{"MSI_KR_IRON_HOWLING_ON", "Physical and magical damage received is reduced."},
	{"MSI_KR_IRON_HOWLING_OFF", "Iron Howling has ended."},
	{"MSI_KR_WIND_VEIL_ON", "Damage received is reduced and movement speed is increased."},
	{"MSI_KR_WIND_VEIL_OFF", "Wind Veil has ended."},
	{"MSI_KR_NATURE_PROTECTION_ON", "Physical and magical damage received is reduced."},
	{"MSI_KR_NATURE_PROTECTION_OFF", "Nature Protection has ended."},
	{"MSI_AT_PULSE_OF_MADNESS_ON", "Pulse of Madness is active."},
	{"MSI_AT_PULSE_OF_MADNESS_OFF", "Pulse of Madness has ended."},
	{"MSI_AT_ALPHA_PHASE_ON", "Alpha Phase is active."},
	{"MSI_AT_ALPHA_PHASE_OFF", "Alpha Phase has ended."},
	{"MSI_AT_FLIP_FLAP_ON", "Critical rate and ranged physical damage are increased."},
	{"MSI_AT_FLIP_FLAP_OFF", "Flip Flap has ended."},
	{"MSI_FLIP_FLAP_TAGET_ON", "Critical rate and ranged physical damage are increased."},
	{"MSI_FLIP_FLAP_TAGET_OFF", "Flip Flap has ended."},
	{"MSI_AT_APEX_PHASE_ON", "Apex Phase is active."},
	{"MSI_AT_APEX_PHASE_OFF", "Apex Phase has ended."},
	{"MSI_AT_NATURE_HARMONY_ON", "Water, wind and earth magic damage is increased and resistance is changed."},
	{"MSI_AT_NATURE_HARMONY_OFF", "Nature Harmony has ended."},
	{"MSI_AT_SOLID_STOMP_ON", "Physical damage received is reduced and earth magic damage is increased."},
	{"MSI_AT_SOLID_STOMP_OFF", "Solid Stomp has ended."},
	{"MSI_THUNDERING_ROD_MAX_ON", "Overcharge is active."},
	{"MSI_THUNDERING_ROD_MAX_OFF", "Overcharge has ended."},
	{"MSI_WARNING_LESS_WINDOWS_10", "This version of Windows is older than Windows 10. The game may not work correctly."},
	{"MSI_ILLEGAL_PROGRAM_MESSAGE", "An illegal program was detected."},
	{"MSI_GAME_SETTINGS_RENDER_SCALING", "Render scaling"},
	{"MSI_GAME_SETTINGS_RENDER_SCALING_TIP", "Changes the resolution the game is drawn at."},
	{"MSI_GAME_SETTINGS_RIGHT", "Right"},
	{"MSI_GAME_SETTINGS_LEFT", "Left"},
	{"MSI_STORE_ONESEC", "Please wait one second and try again."},
	{"MSI_MOVE_SPEED_MAX", "Maximum"},
	{"MSI_MOVE_SPEED_VERYFAST", "Very fast"},
	{"MSI_MOVE_SPEED_FAST", "Fast"},
	{"MSI_MOVE_SPEED_SEMIFAST", "Slightly fast"},
	{"MSI_MOVE_SPEED_NORMAL", "Normal"},
	{"MSI_MOVE_SPEED_SLOW", "Slow"},
	{"MSI_BANK_MAX_TOOLTIP", "Maximum amount"},
	{"MSI_SKILL_DELAY_INFO_TK_SKILL", "Skill delay"},
}

func add(table []byte) ([]byte, int, error) {
	have := map[string]bool{}
	for i, l := range strings.Split(strings.TrimRight(string(table), "\r\n"), "\n") {
		k, _, ok := strings.Cut(strings.TrimRight(l, "\r"), ",")
		name, err := base64.StdEncoding.DecodeString(k)
		if !ok || err != nil {
			return nil, 0, fmt.Errorf("line %d is not base64,base64", i+1)
		}
		have[string(name)] = true
	}
	eol := "\n"
	if bytes.Contains(table, []byte("\r\n")) {
		eol = "\r\n"
	}
	out := bytes.NewBuffer(append([]byte{}, table...))
	if !bytes.HasSuffix(table, []byte("\n")) {
		out.WriteString(eol)
	}
	n := 0
	for _, m := range append(append(derived[:0:0], derived...), added...) {
		if have[m.name] {
			continue
		}
		b := base64.StdEncoding.EncodeToString
		out.WriteString(b([]byte(m.name)) + "," + b([]byte(m.text)) + eol)
		n++
	}
	return out.Bytes(), n, nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: msgstring <in.csv> <out.csv>")
		os.Exit(2)
	}
	in, err := os.ReadFile(os.Args[1])
	if err == nil {
		var out []byte
		var n int
		if out, n, err = add(in); err == nil {
			err = os.WriteFile(os.Args[2], out, 0o644)
			fmt.Println(n, "messages added")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
