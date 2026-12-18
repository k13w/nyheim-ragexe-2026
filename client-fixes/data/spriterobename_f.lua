-- Nyheim: SpriteRobeName_F for the 2026 client. The 2025 functions (ReqRobSprName, ReqRobSprName_V2, IsTopLayer)
-- plus the ones the 2026 client calls: ReqRobSprTopId (the highest robe id) and IsSideLayer.
-- and SaveRobeTopLayer, which reads back SaveData\SpriteRobeTopLayer.lua (the client writes it at each close).
function ReqRobSprName(index)
	local NameMsg = RobeNameTable[index]
	if NameMsg == nil then
		return ""
	end
	return NameMsg
end

function ReqRobSprName_V2(index, in_bResEnglishName)
	if in_bResEnglishName == true and RobeNameTable_Eng ~= nil then
		local NameMsg = RobeNameTable_Eng[index]
		if NameMsg ~= nil then
			return NameMsg
		end
	end
	return ReqRobSprName(index)
end

function IsTopLayer(RobeID)
	if RobeTopLayer == nil then
		return false
	end
	for i, v in ipairs(RobeTopLayer) do
		if v == RobeID then
			return true
		end
	end
	return false
end

function IsSideLayer(RobeID)
	if RobeSideLayer == nil then
		return false
	end
	for i, v in ipairs(RobeSideLayer) do
		if v == RobeID then
			return true
		end
	end
	return false
end

function ReqRobSprTopId()
	local top = 0
	if RobeNameTable ~= nil then
		for k, _ in pairs(RobeNameTable) do
			if type(k) == "number" and k > top then
				top = k
			end
		end
	end
	return top
end

-- The n-th robe id whose layer the player changed; 0 ends the list.
function SaveRobeTopLayer(n)
	if Save_RobeTopLayer == nil then
		return 0
	end
	return Save_RobeTopLayer[n] or 0
end
