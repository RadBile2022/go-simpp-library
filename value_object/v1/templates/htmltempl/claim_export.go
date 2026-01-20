package htmltempl

import "github.com/dev-digitalproject/go-simpp-library/value_object/v1/templates/htmltempl/templtype"

type ClaimPropertyExport struct {
	*templtype.TableExport

	ProjectName  string
	PropertyName string
}

type ClaimRequestRecapExport struct {
	*templtype.TableExport

	ProjectName     string
	TableProperties []*ClaimPropertyExport
}

const bootstrapTemplate = `
	{{define "bootstrap"}}
		<!DOCTYPE html>
		<html lang="en">
			<head>
				<meta charset="UTF-8">
				<meta name="viewport" content="width=device-width, initial-scale=1">
				<title>{{.DocumentTitle}}</title>
				<style>
					/* Common styles for both screen and print */
					*, *::before, *::after {
						margin: 0;
						padding: 0;
						box-sizing: border-box;
						-webkit-print-color-adjust: exact !important;
						print-color-adjust: exact !important;
					}
					body {
						font-family: Arial, sans-serif;
						font-optical-sizing: auto;
						font-size: 10px;
						margin: 0;
						padding: 30px;
						width: 100%;
						height: 100%;
					}
					table {
						border-collapse: collapse;
						border-spacing: 0;
					}
					.table > thead > tr > th,
					.table > tfoot > tr > th,
					.table > tbody > tr > td {
						border: 0.5px solid #000;
					}
					.table th,
					.table td {
						padding: 2px 4px;
					}
					.table {
						width: 100%;
						border: 1px solid #000;
					}
					.table-sub {
						background-color: #f0f0f0;
					}
					.table-child {
						margin-left: 5px;
					}
					.amount {
						text-align: center;
						width: auto;
					}
					.rejected {
						background-color: #FADCDC;
					}
					.missing{
						background-color: #FFF1CA;
					}
					.approved {
						background-color: #9BFFAA;
					}
					.text-center {
						text-align: center;
					}
					.text-left {
						text-align: left;
					}
					.text-right {
						text-align: right;
					}
					.header {
						text-align: center;
						margin-bottom: 20px;
						display: flex;
						flex-direction: column;
						gap: 8px;
					}
					/* Screen-only styles */
					@media screen {
						body {
							overflow: auto;
							background-color: #f9f9f9;
						}
						.container {
							background-color: white;
							padding: 20px;
							max-width: 1200px;
							margin: 0 auto;
						}
					}

					/* Print-specific styles */
					@media print {
						@page {
							size: landscape;
							margin: 0.5cm 0.5cm 1.5cm 0.5cm;
						}
						body {
							padding: 0;
							font-size: 7pt;
						}
						.container {
							width: 100%;
							page-break-after: always;
						}
						.table {
							page-break-inside: auto;
						}
						tr {
							page-break-inside: avoid;
						}
						thead {
							display: table-row-group;
						}
						tfoot {
							display: table-row-group;
						}
						.no-break {
							page-break-inside: avoid;
						}
						.header {
							margin-bottom: 15px;
						}
						* {
							-webkit-print-color-adjust: exact !important;
							print-color-adjust: exact !important;
						}

						/* Add page header with document title */
						@page {
							@top-right {
								content: counter(page) " / " counter(pages);
								font-size: 7pt;
								font-family: Arial, sans-serif;
							}
						}
					}
				</style>
			</head>
			<body>
				{{block "content" .}}{{end}}
			</body>
		</html>
	{{end}}
`

const tableTemplate = tableChildForParentTemplate + tableChildForNonParentTemplate + `
	{{define "table"}}
		<table class="table">
			<thead>
					<tr>
						{{range .Headers}}
							<th colspan="{{.Colspan}}">{{.Title}}</th>
						{{end}}
					</tr>
			</thead>
			<tbody>
				{{range .Rows}}
					<tr>
						{{range .Cells}}
							<td class="{{.Class}}">{{.Value}}</td>
						{{end}}
					</tr>
					{{if gt (len .Evidences) 0}}
						<tr class="no-break print-color table-sub">
							<td colspan="100%">
								{{if gt (len .Children) 0}}
									{{template "tableForParent" .}}
								{{else}}
									{{template "tableForNonParent" .}}
								{{end}}
							</td>
						</tr>
					{{end}}
				{{else}}
					<tr>
						<td colspan="100%" class="text-center">Tidak ada data</td>
					</tr>
				{{end}}
			</tbody>
			<tfoot class="no-break">
				<tr class="no-break">
					{{range .Footers}}
						<th colspan="{{.Colspan}}" class="{{.Class}}">{{.Title}}</th>
					{{end}}
				</tr>
			</tfoot>
		</table>
	{{end}}
`

const tableChildForParentTemplate = `
	{{define "tableForParent"}}
		<table class="table-child">
			<thead>
				<tr>
					<th>General Evidence</th>
					<th>Hasil Evaluasi</th>
					<th>Komentar</th>
				</tr>
			</thead>
			<tbody>
				{{range .Evidences}}
					<tr>
						{{range .Cells}}
							<td class="{{.Class}}">{{.Value}}</td>
						{{end}}
					</tr>
				{{end}}
			</tbody>
			<tfoot>
				<tr>
					<th>Specific Evidences</th>
				</tr>
			</tfoot>
		</table>
		{{ if gt (len .Children) 0}}
			<table class="table-child" style="width: 100% !important;">
				<thead>
					<tr>
						<th>No</th>
						<th>Nama</th>
						<th>Jabatan</th>
						<th>Deskripsi</th>
						<th>Gaji</th>
						<th>Tgl Mulai</th>
						<th>Tgl Akhir</th>
						<th style="background-color: #5ad8f2;">A</th>
						<th style="background-color: #5ad8f2;">B</th>
						<th style="background-color: #5ad8f2;">C</th>
						<th style="background-color: #5ad8f2;">D</th>
						<th style="background-color: #5ad8f2;">E</th>
						<th style="background-color: #F8C45D;">Slip Gaji</th>
						<th style="background-color: #F8C45D;">Kontrak</th>
						<th>Komentar</th>
						<th colspan="3">Evaluasi PLN</th>
					</tr>
				</thead>
				<tbody>
					{{range .Children}}
						<tr>
							{{range .Cells}}
								<td class="{{.Class}}">{{.Value}}</td>
							{{end}}
						</tr>
					{{end}}
				</tbody>
			</table>
		{{end}}
	{{end}}
`

const tableChildForNonParentTemplate = `
	{{define "tableForNonParent"}}
		<table class="table-child">
			<thead>
				<tr>
					<th>Jenis Evidence</th>
					<th>Hasil Evaluasi</th>
					<th>Komentar</th>
				</tr>
			</thead>
			<tbody>
				{{range .Evidences}}
					<tr>
						{{range .Cells}}
							<td class="{{.Class}}">{{.Value}}</td>
						{{end}}
					</tr>
				{{end}}
			</tbody>
		</table>
	{{end}}
`

const colorLegend = `
	{{define "colorLegend"}}
		<div class="legend" style="margin-bottom: 15px; display: flex; gap: 10px; font-size: 10px;">
			<div style="display: flex; align-items: center;">
				<div class="rejected" style="width: 10px; height: 10px; margin-right: 5px;"></div>
				<span>Ditolak</span>
			</div>
			<div style="display: flex; align-items: center;">
				<div class="missing" style="width: 10px; height: 10px; margin-right: 5px;"></div>
				<span>Kurang Evidence</span>
			</div>
			<div style="display: flex; align-items: center;">
				<div class="approved" style="width: 10px; height: 10px; margin-right: 5px;"></div>
				<span>Disetujui</span>
			</div>
		</div>
	{{end}}
`

const ClaimRequestRecapExportTemplate = bootstrapTemplate + tableTemplate + colorLegend + `
	{{template "bootstrap" .}}
	{{define "content"}}
		<div class="container">
			<div class="header">
				<h3>{{.ProjectName}}</h3>
				<h4>Rekapitulasi Permohonan Klaim</h4>
			</div>
			{{template "colorLegend" .}}
			{{template "table" .}}
			<div style="height:20px;width: 1px;"></div>
			{{range .TableProperties}}
				<div class="" style="margin-bottom: 20px;">
					<div class="header">
						<h4>Rekapitulasi Permohonan Klaim - {{.PropertyName}}</h4>
					</div>
					{{template "table" .}}
				</div>
			{{end}}
		</div>
	{{end}}
`

const ClaimPropertiesExportTemplate = bootstrapTemplate + tableTemplate + colorLegend + `
	{{template "bootstrap" .}}
	{{define "content"}}
		<div class="container">
      <div class="header">
        <h3>{{.ProjectName}}</h3>
        <h4>Rekapitulasi Permohonan Klaim - {{.PropertyName}}</h4>
      </div>
			{{template "colorLegend" .}}
			{{template "table" .}}
		</div>
	{{end}}
`
