const DEFAULT_STATUS = "Выберите страну и нажмите «Сделать тик».";

function setStatus(text) {
    document.getElementById("status").textContent = text;
}

async function loadCountries() {
    const select = document.getElementById("countrySelect");
    try {
        const res = await fetch("/countries");
        if (!res.ok) throw new Error("HTTP " + res.status);
        const countries = await res.json();
        for (const [id, country] of Object.entries(countries)) {
            const opt = document.createElement("option");
            opt.value = id;
            opt.textContent = country.name;
            select.appendChild(opt);
        }
    } catch (err) {
        setStatus("Не удалось загрузить страны: " + err.message);
    }
}

function renderState(state) {
    const box = document.getElementById("gameState");
    box.innerHTML = "";

    const header = document.createElement("p");
    header.textContent = `День ${state.time} · Эра: ${state.eraTitle}`;
    box.appendChild(header);

    const table = document.createElement("table");
    table.innerHTML = "<tr><th>Страна</th><th>Население</th><th>ВВП</th><th>Ресурсы</th></tr>";
    for (const country of Object.values(state.countries || {})) {
        const row = document.createElement("tr");
        const resources = Object.values(country.resources || {})
            .map(r => `${r.name}: ${Math.round(r.quantity)}`)
            .join(", ");
        for (const value of [country.name, country.population, Math.round(country.gdp), resources]) {
            const cell = document.createElement("td");
            cell.textContent = value;
            row.appendChild(cell);
        }
        table.appendChild(row);
    }
    box.appendChild(table);
}

async function refreshState() {
    try {
        const res = await fetch("/game");
        if (!res.ok) throw new Error("HTTP " + res.status);
        renderState(await res.json());
    } catch (err) {
        setStatus("Ошибка получения состояния: " + err.message);
    }
}

async function tick() {
    const selected = document.getElementById("countrySelect").value;
    if (!selected) {
        setStatus("Сначала выберите страну!");
        return;
    }
    try {
        const res = await fetch("/tick", { method: "POST" });
        if (!res.ok) throw new Error("HTTP " + res.status);
        const data = await res.json();
        setStatus(`Тик выполнен: день ${data.time}, эра «${data.eraTitle}»`);
        await refreshState();
    } catch (err) {
        setStatus("Ошибка тика: " + err.message);
    }
}

async function saveGame() {
    try {
        const res = await fetch("/save", { method: "POST" });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || "HTTP " + res.status);
        setStatus("Игра сохранена: " + data.file);
    } catch (err) {
        setStatus("Ошибка сохранения: " + err.message);
    }
}

window.addEventListener("DOMContentLoaded", () => {
    setStatus(DEFAULT_STATUS);
    document.getElementById("tickBtn").addEventListener("click", tick);
    document.getElementById("saveBtn").addEventListener("click", saveGame);
    loadCountries();
    refreshState();
});
