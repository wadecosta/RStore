document.addEventListener("DOMContentLoaded", () => {
	/* Edit */
	const editModal = document.getElementById("itemEditModal");

	if (!editModal) return;

	editModal.addEventListener("show.bs.modal", function (event) {
		const button = event.relatedTarget;

		// Item fields
		document.getElementById("item-edit-id").value = button.dataset.id;
		document.getElementById("item-edit-name").value = button.dataset.name;
		document.getElementById("item-edit-sku").value = button.dataset.sku;
		document.getElementById("item-edit-link").value = button.dataset.link;

		// File CANNOT be pre-populated
		document.getElementById("item-edit-image-input").value = "";

		// Checkboxes
		document.getElementById("item-edit-seasonal").checked =
			button.dataset.seasonal === "true";

		document.getElementById("item-edit-sold").checked =
			button.dataset.sold === "true";

		/* Current Image */
		const imageContainer = document.getElementById("current-item-image");
		const imagePath = button.dataset.image;

		imageContainer.innerHTML = "";

		if (imagePath && imagePath.trim() !== "") {
			const img = document.createElement("img");

			img.src = imagePath;
			img.alt = "Current item image";
			img.className = "img-thumbnail";
			img.style.maxWidth = "150px";

			img.onerror = function () {
				console.error("Unable to load image:", imagePath);
				imageContainer.innerHTML = 
					'<p class="text-secondary mb-0">No Image Available</p>';
			};

			imageContainer.appendChild(img);
		} else {
			imageContainer.innerHTML =
				'<p class="text-secondary mb-0">No Image Available</p>';
		}
	});
});
