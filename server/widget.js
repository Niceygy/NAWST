const nawst = function () {
    console.log("[NAWST] Loading... Please stand by.")
    fetch("{{ .scriptIngestURL }}", {
        headers: {
            "Content-Type": "application/json",
            "X-Build-Version": "{{ .buildVersion }}",
        },
        method: "POST",
        body: JSON.stringify({
            tz: Intl.DateTimeFormat().resolvedOptions().timeZone, //timezone
            dm: window.location.hostname, //domain, e.g. niceygy.net
            pt: window.location.pathname, //path, e.g. /home/article
        })
    }).then((_) => console.log("[NAWST]: Sent\n[NAWST]: For more info, see https://niceygy.net/projects/nawst"))
    .catch((err) => console.log(`[NAWST] Response ERROR! '${err}'`))
}

if (document.readyState === "complete" || document.readyState === "interactive") {
    nawst()
} else {
    window.addEventListener("load", nawst);
}