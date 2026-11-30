const CSVExportModal = document.getElementById("CSVExportModal");

CSVExportModal.addEventListener("show.bs.modal", function (event) {
	const button = event.relatedTarget;
	document.getElementById("table_name").value = button.dataset.tableName;
});
