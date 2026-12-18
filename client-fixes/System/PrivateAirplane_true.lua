-- Nyheim: o dirigivel particular (Renewal) fica desligado no cliente 2026.
-- O arquivo de 2024 chama InsertEndableMap(nome), mas o exe 2026 espera InsertEndableMap(nome, {needLevel,
-- needClearQuest, needHaveItem}); carregar o arquivo antigo, mesmo adaptado, corrompe o estado Lua do exe e o
-- jogo fecha sozinho (heap corruption, 0xC0000374) segundos ou minutos depois. Sem mapas, o recurso fica sem uso.

-- o exe chama main() e espera (true, texto)
function main()
	return true, "good"
end
