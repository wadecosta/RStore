const CSVImportModal = document.getElementById("CSVImportModal");

CSVImportModal.addEventListener("show.bs.modal", function (event) {
	const button = event.relatedTarget;
	const table_name = button.getAttribute("data-table-name");

	document.getElementById("import_table_name").value = table_name;
});
