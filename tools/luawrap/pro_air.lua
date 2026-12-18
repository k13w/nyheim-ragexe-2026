-- Nyheim: the 2024 PrivateAirplane_True for the 2026 client, whose InsertEndableMap also takes a table of
-- requirements (needLevel, needClearQuest, needHaveItem). The original chunk runs unchanged with none.
local __InsertEndableMap = InsertEndableMap
InsertEndableMap = function(name, need)
	if need == nil then need = {} end
	return __InsertEndableMap(name, need)
end
