package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/mozillazg/go-pinyin"
	"github.com/go-ego/gse"
	"fyne.io/fyne/v2/theme"
)

func toCamelCase(s []string) string {
	var result string
	for _, part := range s {
		if len(part) > 0 {
			result += strings.ToUpper(string(part[0])) + strings.ToLower(part[1:])
		}
	}
	return result
}

// gse 分词 + 转驼峰拼音
func toCamelCaseFromChinese(text string) string {
	var seg gse.Segmenter
	seg.LoadDict()

	segments := seg.Segment([]byte(text))
	words := gse.ToSlice(segments)

	args := pinyin.NewArgs()
	var pinyins []string
	for _, word := range words {
		py := pinyin.Pinyin(word, args)
		for _, item := range py {
			pinyins = append(pinyins, item[0]) // 每个字的全拼
		}
	}

	return toCamelCase(pinyins)
}

func toPinyin(text string) (full []string, initials []string) {
	args := pinyin.NewArgs()
	py := pinyin.Pinyin(text, args)
	var f, i []string
	for _, item := range py {
		f = append(f, item[0])
		i = append(i, string(item[0][0]))
	}
	fullStr := strings.Join(f, "")
	initialsStr := strings.Join(i, "")
	fullVariants := []string{
		fullStr,                               // zhangsan
		strings.Title(fullStr),                // Zhangsan
		strings.ToTitle(fullStr),              // ZHANGSAN
		toCamelCaseFromChinese(text),                  // ZhangSan
	}

	initialsVariants := []string{
		initialsStr,                           // zs
		strings.ToUpper(initialsStr),          // ZS
		strings.Title(initialsStr),            // Zs
	}
	return fullVariants, initialsVariants
}

func permutations(parts [][]string) [][][]string {
	n := len(parts)
	var result [][][]string

	var backtrack func(int)
	curr := make([][]string, n)
	used := make([]bool, n)

	backtrack = func(depth int) {
		if depth == n {
			clone := make([][]string, n)
			copy(clone, curr)
			result = append(result, append([][]string{}, clone...))
			return
		}
		for i := 0; i < n; i++ {
			if !used[i] {
				used[i] = true
				curr[depth] = parts[i]
				backtrack(depth + 1)
				used[i] = false
			}
		}
	}
	backtrack(0)
	return result
}

func combineAllOrdersWithSingles(parts [][]string, separators []string, position string, filter []string) []string {
	var mu sync.Mutex
	resultSet := make(map[string]struct{})
	var wg sync.WaitGroup

	allOrders := permutations(parts)

	for _, p := range parts {
		for _, val := range p {
			skip := false
			for _, f := range filter {
				if strings.Contains(val, f) {
					skip = true
					break
				}
			}
			if !skip {
				resultSet[val] = struct{}{}
			}
		}
	}

	for _, order := range allOrders {
		wg.Add(1)
		go func(order [][]string) {
			defer wg.Done()
			local := make([]string, 0)
			var dfs func(index int, current []string)
			dfs = func(index int, current []string) {
				if index == len(order) {
					for _, sep := range separators {
						joined := ""
						switch position {
						case "infix":
							joined = strings.Join(current, sep)
						case "prefix":
							joined = sep + strings.Join(current, "")
						case "suffix":
							joined = strings.Join(current, "") + sep
						default:
							joined = strings.Join(current, "")
						}
						skip := false
						for _, f := range filter {
							if strings.Contains(joined, f) {
								skip = true
								break
							}
						}
						if !skip {
							local = append(local, joined)
						}
					}
					return
				}
				for _, val := range order[index] {
					dfs(index+1, append(current, val))
				}
			}
			dfs(0, []string{})
			mu.Lock()
			for _, item := range local {
				resultSet[item] = struct{}{}
			}
			mu.Unlock()
		}(order)
	}

	wg.Wait()

	result := make([]string, 0, len(resultSet))
	for item := range resultSet {
		result = append(result, item)
	}
	return result
}

func main() {
	a := app.New()
	a.Settings().SetTheme(theme.DarkTheme())
	w := a.NewWindow("UserDict Generator by luckyeast")

	chineseInput := widget.NewEntry()
	strInput := widget.NewEntry()
	numInput := widget.NewEntry()
	sepInput := widget.NewEntry()
	filterInput := widget.NewEntry()
	posSelect := widget.NewSelect([]string{"infix", "prefix", "suffix", "none"}, func(string) {})
	posSelect.SetSelected("infix")

	output := widget.NewMultiLineEntry()
	output.SetMinRowsVisible(20)
	statusLabel := widget.NewLabel("")

	var results []string

	generateBtn := widget.NewButton("生成", func() {
		go func() {
			statusLabel.SetText("生成中，请稍候...")
			time.Sleep(50 * time.Millisecond)

			chs := strings.Fields(chineseInput.Text)
			strs := strings.Fields(strInput.Text)
			nums := strings.Fields(numInput.Text)
			separators := strings.Fields(sepInput.Text)
			if len(separators) == 0 {
				separators = []string{""}
			} else {
				hasEmpty := false
				for _, s := range separators {
					if s == "" {
						hasEmpty = true
						break
					}
				}
				if !hasEmpty {
					separators = append(separators, "")
				}
			}
			filterWords := strings.Fields(filterInput.Text)

			chParts := []string{}
			for _, word := range chs {
				chParts = append(chParts, word)
				full, init := toPinyin(word)
				chParts = append(chParts, full...)
				chParts = append(chParts, init...)
			}

			parts := [][]string{}
			if len(chParts) > 0 {
				parts = append(parts, chParts)
			}
			if len(strs) > 0 {
				strVariants := [][]string{}
				for _, s := range strs {
					strVariants = append(strVariants, []string{
						s,                             // 原始
						strings.Title(s),              // 首字母大写：admin -> Admin
						strings.ToUpper(s),            // 全大写：ADMIN
					})
				}
				for _, v := range strVariants {
					parts = append(parts, v)
				}
			}
			if len(nums) > 0 {
				parts = append(parts, nums)
			}
			if len(parts) < 1 {
				statusLabel.SetText("请至少输入一类内容（中文、字符串、数字）")
				return
			}

			results = combineAllOrdersWithSingles(parts, separators, posSelect.Selected, filterWords)
			output.SetText(strings.Join(results, "\n"))
			statusLabel.SetText(fmt.Sprintf("生成完成，共 %d 条", len(results)))
		}()
	})

	exportBtn := widget.NewButton("导出", func() {
		if len(results) == 0 {
			dialog.ShowInformation("提示", "请先生成数据", w)
			return
		}
		fd := dialog.NewFileSave(func(uc fyne.URIWriteCloser, err error) {
			if err != nil || uc == nil {
				return
			}
			defer uc.Close()
			uc.Write([]byte(strings.Join(results, "\n")))
			dialog.ShowInformation("导出成功", "文件已保存", w)
		}, w)
		fd.SetFileName("users.txt")
		fd.Show()
	})

	form := widget.NewForm(
		widget.NewFormItem("中文（如 张三 李四）", chineseInput),
		widget.NewFormItem("字符串（如 admin test）", strInput),
		widget.NewFormItem("数字（如 123 001）", numInput),
		widget.NewFormItem("连接符（如 _ - @）", sepInput),
		widget.NewFormItem("插入位置", posSelect),
		widget.NewFormItem("过滤词（排除包含的）", filterInput),
	)

	mainLayout := container.NewVBox(
		form,
		container.NewHBox(generateBtn, exportBtn),
		statusLabel,
		output,
	)

	w.SetContent(mainLayout)
	w.Resize(fyne.NewSize(700, 720))
	w.ShowAndRun()
}
