(() => {
    "use strict";

    const $ = (sel) => document.querySelector(sel);
    const $$ = (sel) => Array.from(document.querySelectorAll(sel));

    let chart = null;

    (async function loadEquations() {
        try {
            const r = await fetch("/api/equations");
            const list = await r.json();
            const sel = $("#eqSelect");
            sel.innerHTML = "";
            (list || []).forEach(eq => {
                const opt = document.createElement("option");
                opt.value = eq.key;
                opt.textContent = eq.label;
                sel.appendChild(opt);
            });
        } catch (e) {
            showError(`Не удалось загрузить список уравнений: ${e.message}`);
        }
    })();

    $("#computeBtn").addEventListener("click", compute);

    function showError(msg) {
        const box = $("#errorBox");
        box.textContent = msg;
        box.hidden = false;
    }
    function hideError() { $("#errorBox").hidden = true; $("#errorBox").textContent = ""; }
    function showWarning(msg) {
        const box = $("#warningBox");
        if (!msg) { box.hidden = true; box.textContent = ""; return; }
        box.textContent = msg;
        box.hidden = false;
    }

    async function compute() {
        hideError();
        showWarning("");

        const methods = $$('.methods input[type="checkbox"]')
            .filter(c => c.checked)
            .map(c => c.dataset.method);
        if (methods.length === 0) { showError("Выберите хотя бы один метод."); return; }

        const payload = {
            equation: $("#eqSelect").value,
            x0: $("#x0Input").value,
            y0: $("#y0Input").value,
            xn: $("#xnInput").value,
            h: $("#hInput").value,
            eps: $("#epsInput").value,
            methods,
        };

        let data;
        try {
            const r = await fetch("/api/solve", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });
            data = await r.json();
        } catch (e) {
            showError(`Сетевая ошибка: ${e.message}`);
            return;
        }
        if (data.error) { showError(data.error); return; }
        if (data.warning) showWarning(data.warning);

        renderResults(data);
    }

    function fmt(v) {
        if (!isFinite(v)) return String(v);
        return Number(v).toPrecision(12).replace(/0+$/, "").replace(/\.$/, "");
    }
    function fmtErr(v) {
        if (!isFinite(v)) return String(v);
        if (v !== 0 && Math.abs(v) < 1e-4) return v.toExponential(3);
        return Number(v).toPrecision(6).replace(/0+$/, "").replace(/\.$/, "");
    }

    function renderResults(data) {
        $("#resultsCard").hidden = false;

        const meta = [];
        meta.push(`${data.equation}`);
        meta.push(`x₀ = ${fmt(data.x0)}`);
        meta.push(`y₀ = ${fmt(data.y0)}`);
        meta.push(`xₙ = ${fmt(data.xn)}`);
        meta.push(`h = ${fmt(data.h)}`);
        meta.push(`n = ${data.n}`);
        $("#resultsMeta").textContent = meta.join("  •  ");

        const accBody = $("#accuracyTable tbody");
        accBody.innerHTML = "";
        for (const m of data.results) {
            const tr = document.createElement("tr");
            const tdM = document.createElement("td"); tdM.textContent = m.method;
            const tdT = document.createElement("td");
            const tdV = document.createElement("td"); tdV.className = "value";
            if (!m.valid) {
                tdT.textContent = m.kind;
                tdV.textContent = "—";
                const note = document.createElement("td");
                note.className = "method-error";
                note.textContent = m.error || "ошибка";
                tr.appendChild(tdM); tr.appendChild(tdT); tr.appendChild(note);
                accBody.appendChild(tr);
                continue;
            }
            if (m.accuracy.type === "runge") {
                tdT.textContent = `правило Рунге (p = ${m.accuracy.order})`;
            } else {
                tdT.textContent = "точное решение: max|yточн − yᵢ|";
            }
            tdV.textContent = fmtErr(m.accuracy.value);
            tr.appendChild(tdM); tr.appendChild(tdT); tr.appendChild(tdV);
            accBody.appendChild(tr);
        }

        const wrap = $("#tablesWrap");
        wrap.innerHTML = "";
        let first = true;
        for (const m of data.results) {
            if (!m.valid) continue;
            const det = document.createElement("details");
            if (first) { det.open = true; first = false; }
            const sum = document.createElement("summary");
            sum.textContent = m.method;
            det.appendChild(sum);

            const div = document.createElement("div");
            div.className = "diff-table-wrap";
            div.innerHTML = solutionTableHTML(m.rows);
            det.appendChild(div);
            wrap.appendChild(det);
        }

        drawChart(data);
    }

    function solutionTableHTML(rows) {
        let html = '<table class="diff-table"><thead><tr>' +
            "<th>i</th><th>xᵢ</th><th>yᵢ</th><th>y(xᵢ) точн.</th><th>|yточн − yᵢ|</th>" +
            "</tr></thead><tbody>";
        for (const r of rows) {
            html += `<tr><td>${r.i}</td>` +
                `<td class="value">${fmt(r.x)}</td>` +
                `<td class="value">${fmt(r.y)}</td>` +
                `<td class="value">${fmt(r.y_exact)}</td>` +
                `<td class="value">${fmtErr(r.error)}</td></tr>`;
        }
        html += "</tbody></table>";
        return html;
    }

    function niceStep(range, target) {
        if (!(range > 0) || !isFinite(range)) return 1;
        const rough = range / target;
        const pow10 = Math.pow(10, Math.floor(Math.log10(rough)));
        const n = rough / pow10;
        let step;
        if (n < 1.5) step = 1;
        else if (n < 3) step = 2;
        else if (n < 7) step = 5;
        else step = 10;
        return step * pow10;
    }

    function niceBounds(dataLo, dataHi, target) {
        if (dataLo === dataHi) { dataLo -= 0.5; dataHi += 0.5; }
        const range = dataHi - dataLo;
        const pad = range * 0.07;
        let lo1 = dataLo - pad;
        let hi1 = dataHi + pad;
        const step = niceStep(hi1 - lo1, target);
        let lo = Math.floor(lo1 / step) * step;
        let hi = Math.ceil(hi1 / step) * step;
        if (dataLo >= 0 && lo < 0) lo = 0;
        if (dataHi <= 0 && hi > 0) hi = 0;
        lo = +lo.toFixed(12);
        hi = +hi.toFixed(12);
        return [lo, hi, step];
    }

    function tickLabel(v) {
        if (Math.abs(v) < 1e-12) return "0";
        return (+v.toFixed(6)).toString();
    }

    function drawArrowHead(ctx, tipX, tipY, dir, len, half) {
        ctx.beginPath();
        if (dir === "right") {
            ctx.moveTo(tipX, tipY);
            ctx.lineTo(tipX - len, tipY - half);
            ctx.lineTo(tipX - len, tipY + half);
        } else {
            ctx.moveTo(tipX, tipY);
            ctx.lineTo(tipX - half, tipY + len);
            ctx.lineTo(tipX + half, tipY + len);
        }
        ctx.closePath();
        ctx.fill();
    }

    const axesPlugin = {
        id: "axesArrows",
        afterDatasetsDraw(chart) {
            const { ctx, chartArea, scales } = chart;
            const xs = scales.x, ys = scales.y;
            const hasYZero = ys.min < -1e-12 && ys.max > 1e-12;
            const hasXZero = xs.min < -1e-12 && xs.max > 1e-12;
            const xAxisY = hasYZero ? ys.getPixelForValue(0) : chartArea.bottom;
            const yAxisX = hasXZero ? xs.getPixelForValue(0) : chartArea.left;

            const ext = 10, aLen = 9, aHalf = 4;

            ctx.save();
            ctx.strokeStyle = "#111";
            ctx.fillStyle = "#111";
            ctx.lineWidth = 1.5;

            if (hasYZero) {
                ctx.beginPath();
                ctx.moveTo(chartArea.left, xAxisY);
                ctx.lineTo(chartArea.right, xAxisY);
                ctx.stroke();
            }
            if (hasXZero) {
                ctx.beginPath();
                ctx.moveTo(yAxisX, chartArea.top);
                ctx.lineTo(yAxisX, chartArea.bottom);
                ctx.stroke();
            }

            if (hasYZero) {
                drawArrowHead(ctx, chartArea.right, xAxisY, "right", aLen, aHalf);
            } else {
                ctx.beginPath();
                ctx.moveTo(chartArea.right, xAxisY);
                ctx.lineTo(chartArea.right + ext, xAxisY);
                ctx.stroke();
                drawArrowHead(ctx, chartArea.right + ext + aLen, xAxisY, "right", aLen, aHalf);
            }

            if (hasXZero) {
                drawArrowHead(ctx, yAxisX, chartArea.top, "up", aLen, aHalf);
            } else {
                ctx.beginPath();
                ctx.moveTo(yAxisX, chartArea.top);
                ctx.lineTo(yAxisX, chartArea.top - ext);
                ctx.stroke();
                drawArrowHead(ctx, yAxisX, chartArea.top - ext - aLen, "up", aLen, aHalf);
            }

            ctx.restore();
        },
    };

    function drawChart(data) {
        const methodColors = ["#1f77b4", "#2ca02c", "#d62728", "#9467bd", "#ff7f0e"];

        const xsAll = [], ysAll = [];
        (data.exact_curve || []).forEach(p => { xsAll.push(p.x); ysAll.push(p.y); });
        (data.plot_curves || []).forEach(c => c.points.forEach(p => { xsAll.push(p.x); ysAll.push(p.y); }));
        if (xsAll.length === 0) { xsAll.push(0, 1); ysAll.push(0, 1); }

        const [xLo, xHi, xStep] = niceBounds(Math.min(...xsAll), Math.max(...xsAll), 7);
        const [yLo, yHi, yStep] = niceBounds(Math.min(...ysAll), Math.max(...ysAll), 6);

        const datasets = [];
        datasets.push({
            type: "line",
            label: "Точное решение",
            data: data.exact_curve || [],
            borderColor: "#111111",
            backgroundColor: "#111111",
            borderWidth: 2.4,
            pointRadius: 0,
            tension: 0,
            fill: false,
            order: 0,
        });
        (data.plot_curves || []).forEach((curve, idx) => {
            const color = methodColors[idx % methodColors.length];
            datasets.push({
                type: "line",
                label: curve.name,
                data: curve.points,
                borderColor: color,
                backgroundColor: color,
                borderWidth: 1.5,
                pointRadius: 2.6,
                pointHoverRadius: 2.6,
                tension: 0,
                fill: false,
                order: idx + 1,
            });
        });

        const tickFont = { size: 11, family: "'SF Mono', 'JetBrains Mono', Menlo, Consolas, monospace" };
        const titleFont = { size: 13, weight: "600" };

        if (chart) chart.destroy();
        const ctx = $("#chart").getContext("2d");
        chart = new Chart(ctx, {
            data: { datasets },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                animation: false,
                hover: { mode: null },
                layout: { padding: { top: 30, right: 32, bottom: 6, left: 6 } },
                scales: {
                    x: {
                        type: "linear",
                        min: xLo, max: xHi,
                        title: { display: true, text: "x", color: "#111", font: titleFont, padding: { top: 6 } },
                        border: { color: "#111", width: 1.5 },
                        grid:   { color: "#ececec", tickColor: "#111", tickLength: 6, lineWidth: 1, drawTicks: true },
                        ticks:  { stepSize: xStep, color: "#111", font: tickFont, maxRotation: 0, autoSkipPadding: 12, callback: tickLabel },
                    },
                    y: {
                        type: "linear",
                        min: yLo, max: yHi,
                        title: { display: true, text: "y", color: "#111", font: titleFont, padding: { bottom: 6 } },
                        border: { color: "#111", width: 1.5 },
                        grid:   { color: "#ececec", tickColor: "#111", tickLength: 6, lineWidth: 1, drawTicks: true },
                        ticks:  { stepSize: yStep, color: "#111", font: tickFont, autoSkipPadding: 8, callback: tickLabel },
                    },
                },
                plugins: {
                    legend: {
                        position: "bottom",
                        labels: { color: "#111", boxWidth: 24, font: { size: 12 }, padding: 12 },
                    },
                    tooltip: { enabled: false },
                },
                events: ["click", "mousemove", "mouseout"],
                parsing: false,
            },
            plugins: [axesPlugin],
        });
    }
})();
