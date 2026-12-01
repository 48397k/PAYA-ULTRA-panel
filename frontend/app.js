
const $ = id => document.getElementById(id);

async function api(url, options = {}) {
    const response = await fetch(url, {
        credentials: "same-origin",
        ...options,
        headers: {
            "Content-Type": "application/json",
            ...(options.headers || {})
        }
    });

    const data = await response.json().catch(() => ({}));

    if (response.status === 401) {
        location.href = "/login.html";
        throw new Error("Session expired");
    }

    if (!response.ok) {
        throw new Error(data.error || "Request failed");
    }

    return data;
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, c => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    })[c]);
}

function formatBytes(bytes) {
    return (Number(bytes || 0) / 1073741824).toFixed(2) + " GB";
}

async function refresh() {
    const [stats, data] = await Promise.all([
        api("/api/stats"),
        api("/api/clients")
    ]);

    $("total").textContent = stats.total_clients;
    $("active").textContent = stats.active_clients;
    $("traffic").textContent = formatBytes(stats.used_bytes);

    $("clientRows").innerHTML = data.clients.length
        ? data.clients.map(client => `
            <tr>
                <td>${escapeHTML(client.name)}</td>
                <td>${escapeHTML(client.protocol)}</td>
                <td title="${escapeHTML(client.uuid)}">
                    ${escapeHTML(client.uuid.slice(0, 12))}...
                </td>
                <td>${(client.limit_bytes / 1073741824).toFixed(2)} GB</td>
                <td>${formatBytes(client.used_bytes)}</td>
                <td>${client.expires_at
                    ? escapeHTML(client.expires_at.slice(0, 10))
                    : "Never"}</td>
                <td class="status">
                    ${client.enabled ? "Enabled" : "Disabled"}
                </td>
                <td>
                    <button class="delete" data-delete="${escapeHTML(client.id)}">
                        Delete
                    </button>
                    <a class="subscription"
                       target="_blank"
                       rel="noopener"
                       href="/api/subscription/${encodeURIComponent(client.subscription_token)}">
                       JSON
                    </a>
                    <button data-qr="${escapeHTML(client.uuid)}">
                       QR
                    </button>
                </td>
            </tr>
        `).join("")
        : '<tr><td colspan="8">No clients yet.</td></tr>';
}

async function initialize() {
    try {
        await api("/api/me");

        $("loading").hidden = true;
        $("app").hidden = false;

        await refresh();

        const engine = await api("/api/engine/status");

        $("engineStatus").textContent =
            engine.installed ? "Installed" : "Missing";

        $("engineInfo").textContent =
            engine.version || engine.error || "Engine unavailable";

        $("addClient").onclick = () => {
            $("clientForm").hidden = false;
        };

        $("cancel").onclick = () => {
            $("clientForm").hidden = true;
            $("clientForm").reset();
        };

        $("clientForm").onsubmit = async event => {
            event.preventDefault();

            $("formError").textContent = "";

            try {
                await api("/api/clients", {
                    method: "POST",
                    body: JSON.stringify({
                        name: $("clientName").value,
                        limit_gb: Number($("clientLimit").value),
                        expires_at: $("clientExpiry").value
                    })
                });

                $("clientForm").reset();
                $("clientForm").hidden = true;

                await refresh();
            } catch (error) {
                $("formError").textContent = error.message;
            }
        };

        $("clientRows").onclick = async event => {
            const remove = event.target.closest("[data-delete]");
            const qr = event.target.closest("[data-qr]");

            if (remove) {
                if (!confirm("Delete this client?")) return;

                try {
                    await api(
                        "/api/clients/" + remove.dataset.delete,
                        {method: "DELETE"}
                    );

                    await refresh();
                } catch (error) {
                    alert(error.message);
                }
            }

            if (qr) {
                const link = "vless://" + qr.dataset.qr;
                alert("This is a UUID only, not a complete connection link.");
            }
        };

        $("applyEngine").onclick = async () => {
            $("engineMessage").textContent = "Applying...";

            try {
                await api("/api/engine/apply", {
                    method: "POST"
                });

                $("engineMessage").textContent =
                    "Configuration applied successfully.";
            } catch (error) {
                $("engineMessage").textContent = error.message;
            }
        };

        $("logout").onclick = async () => {
            try {
                await api("/api/logout", {method: "POST"});
            } finally {
                location.href = "/login.html";
            }
        };

        setInterval(() => {
            refresh().catch(console.error);
        }, 30000);

    } catch (error) {
        if (error.message !== "Session expired") {
            $("loading").textContent =
                "Cannot connect to PAYA backend: " + error.message;
        }
    }
}

initialize();
