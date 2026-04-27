package backend

// see https://github.com/matrix-org/synapse/blob/be65a8ec0195955c15fdb179c9158b187638e39a/synapse/types/__init__.py#L822
// s4874467276_757284974_12034844_2772632589_2998192728_190388272_1313129841_10455408288_0_273435
// ex. `s2633508_17_338_6732159_1082514_541479_274711_265584_1_379`

type NextBatchst struct {
	RoomKey                 string
	PresenceKey             string
	TypingKey               string
	ReceiptKey              string
	AccountDataKey          string
	PushRulesKey            string
	ToDeviceKey             string
	DeviceListKey           string
	GroupsKey               string
	UnpartialStatedRoomsKey string
}
