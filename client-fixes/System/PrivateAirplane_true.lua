-- Nyheim: o dirigivel particular (Renewal) fica desligado no cliente 2026.
-- O arquivo de 2024 chama InsertEndableMap(nome), mas o exe 2026 espera InsertEndableMap(nome, {needLevel,
-- needClearQuest, needHaveItem}) e mostra um aviso de erro. (A queda que se atribuia a ele era do loader do exe: veja
-- "O crash" no README.) Sem mapas, o recurso fica sem uso.

-- o exe chama main() e espera (true, texto)
function main()
	return true, "good"
end
