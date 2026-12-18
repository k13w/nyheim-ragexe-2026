-- Nyheim: the 2025 monster_size_effect_new for the 2026 client, whose AddEffect takes two more arguments
-- (a boolean and a float). The original chunk runs unchanged; AddEffect fills them in.
local __AddEffect = AddEffect
AddEffect = function(id, effect, flag, scale)
	if flag == nil then flag = false end
	if scale == nil then scale = 1.0 end
	return __AddEffect(id, effect, flag, scale)
end
