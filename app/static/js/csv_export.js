const CSVExportModal = document.getElementById("CSVExportModal");

CSVExportModal.addEventListener("show.bs.modal", function (event) {
	const button = event.relatedTarget;
	const table_name = button.getAttribute("data-table-name");

	document.getElementById("export_table_name").value = table_name;
});
