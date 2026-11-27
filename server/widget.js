const nawst = function () {
    console.log("[NAWST] Loading... Please stand by.")

    const pageStatusCode = performance.getEntriesByType("navigation")[0].responseStatus;
    const serverURL = "{{ .serverAddress }}"
    var endpoint = "/script/ingest"
    var payloadBody = {};
    
    // if ((pageStatusCode == 200 || pageStatusCode == undefined) && window.NAWST_ERROR_MSG == undefined) {
        payloadBody = {
            tz: Intl.DateTimeFormat().resolvedOptions().timeZone, //timezone
            dm: window.location.hostname, //domain, e.g. niceygy.net
            pt: window.location.pathname, //path, e.g. /home/article
        };
    // } else {
    //     payloadBody = {
    //         ms: window.NAWST_ERROR_MSG ? window.NAWST_ERROR_MSG : pageStatusCode, //error message
    //         dm: window.location.hostname, //domain, e.g. niceygy.net
    //         pt: window.location.pathname, //path, e.g. /home/article
    //     };
    //     endpoint = "/script/errorIngest"
    // }
    fetch(`${serverURL}${endpoint}`, {
        headers: {
            "Content-Type": "application/json",
            "X-Build-Version": "{{ .buildVersion }}",
        },
        method: "POST",
        body: JSON.stringify(payloadBody)
    }).then((_) => console.log("[NAWST]: Sent\n[NAWST]: For more info, see https://niceygy.net/projects/nawst"))
    .catch((err) => console.log(`[NAWST] Response ERROR! '${err}'`))
}

if (document.readyState === "complete" || document.readyState === "interactive") {
    nawst()
} else {
    window.addEventListener("load", nawst);
}