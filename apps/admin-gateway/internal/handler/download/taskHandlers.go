package download

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest/httpx"
	downloadlogic "lucky/apps/admin-gateway/internal/logic/download"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func ListExportTasksHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListExportTasksReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := downloadlogic.NewTaskLogic(r.Context(), svcCtx).List(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func RetryExportTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ExportTaskPathReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := downloadlogic.NewTaskLogic(r.Context(), svcCtx).Retry(req.Id)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func DownloadExportTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ExportTaskPathReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		task, err := downloadlogic.NewTaskLogic(r.Context(), svcCtx).Get(req.Id)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if task.Status != ops.ExportTaskStatus_EXPORT_TASK_STATUS_SUCCESS {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("导出文件不可下载"))
			return
		}
		filename := task.Filename
		if filename == "" {
			filename = "export.xlsx"
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(filename, `"`, "")+`"`)
		_ = writeXLSX(w, task.TaskType)
	}
}

func writeXLSX(w http.ResponseWriter, taskType string) error {
	headers, rows := sampleExportRows(taskType)
	archive := zip.NewWriter(w)
	defer archive.Close()
	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`,
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="数据" sheetId="1" r:id="rId1"/></sheets>
</workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`,
		"xl/worksheets/sheet1.xml": xlsxSheet(headers, rows),
	}
	for name, body := range files {
		entry, err := archive.Create(name)
		if err != nil {
			return err
		}
		if _, err := entry.Write([]byte(body)); err != nil {
			return err
		}
	}
	return nil
}

func sampleExportRows(taskType string) ([]string, [][]string) {
	switch taskType {
	case "delivery_order_export":
		return []string{"订单号", "用户ID", "状态", "收件人", "物流单号"},
			[][]string{
				{"SH20261201001", "1000012", "已发货", "张三", "SF1234567890"},
				{"SH20261201002", "1000011", "待发货", "李四", ""},
				{"SH20261130008", "1000003", "已完成", "王五", "YT9876543210"},
			}
	case "gacha_revenue_export":
		return []string{"日期", "赏池ID", "赏池名称", "抽赏次数", "抽赏金额(分)"},
			[][]string{
				{"2026-12-02", "1000001", "夏日限定吉赏", "320", "316800"},
				{"2026-12-01", "2000001", "夏日限定无限赏", "286", "283140"},
				{"2026-11-30", "3000001", "对对碰幸运池", "198", "196020"},
			}
	default:
		return []string{"用户ID", "昵称", "商品名称", "数量", "状态"},
			[][]string{
				{"1000012", "13800138000", "限定手办", "1", "在仓"},
				{"1000011", "Front Test", "联名徽章", "2", "在仓"},
				{"1000003", "Cash", "收藏卡牌", "1", "已发货"},
			}
	}
}

func xlsxSheet(headers []string, rows [][]string) string {
	var builder strings.Builder
	builder.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	writeRow := func(values []string, rowIndex int) {
		builder.WriteString(fmt.Sprintf(`<row r="%d">`, rowIndex))
		for index, value := range values {
			builder.WriteString(fmt.Sprintf(`<c r="%s%d" t="inlineStr"><is><t>`, excelColumn(index+1), rowIndex))
			_ = xml.EscapeText(&builder, []byte(value))
			builder.WriteString(`</t></is></c>`)
		}
		builder.WriteString(`</row>`)
	}
	writeRow(headers, 1)
	for index, row := range rows {
		writeRow(row, index+2)
	}
	builder.WriteString(`</sheetData></worksheet>`)
	return builder.String()
}

func excelColumn(index int) string {
	result := ""
	for index > 0 {
		index--
		result = string(rune('A'+index%26)) + result
		index /= 26
	}
	return result
}
