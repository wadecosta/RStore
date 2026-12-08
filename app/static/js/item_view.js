
const itemViewModal = document.getElementById("itemViewModal");

itemViewModal.addEventListener("show.bs.modal", function (event) {

    const button = event.relatedTarget;

    // Item Information
    document.getElementById("view-item-name").textContent =
        button.dataset.name || "N/A";

    document.getElementById("view-item-sku").textContent =
        button.dataset.sku || "N/A";

    // Item Link
    const linkContainer = document.getElementById("view-item-link");
    const link = button.dataset.link;

    if (link) {
        const anchor = document.createElement("a");
        anchor.href = link;
        anchor.textContent = link;
        anchor.target = "_blank";
        anchor.rel = "noopener noreferrer";
        anchor.className = "text-info";

        linkContainer.replaceChildren(anchor);
    } else {
        linkContainer.textContent = "No Link Available";
    }

    // Item Image
    const imageContainer = document.getElementById("view-item-image");
    const image = button.dataset.image;

    imageContainer.replaceChildren();

    if (image) {
        const img = document.createElement("img");
        img.src = image;
        img.alt = button.dataset.name || "Item Image";
        img.className = "img-fluid rounded";
        img.style.maxHeight = "250px";

        imageContainer.appendChild(img);
    } else {
        const message = document.createElement("p");
        message.className = "text-secondary mb-0";
        message.textContent = "No Image Available";

        imageContainer.appendChild(message);
    }

    // Seasonal Status
    document.getElementById("view-item-seasonal").checked =
        button.dataset.seasonal === "true";

    // Resale Status
    document.getElementById("view-item-sold").checked =
        button.dataset.sold === "true";
});

