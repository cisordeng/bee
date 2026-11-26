// Copyright 2013 bee authors
//
// Licensed under the Apache License, Version 2.0 (the "License"): you may
// not use this file except in compliance with the License. You may obtain
// a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
// WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
// License for the specific language governing permissions and limitations
// under the License.

package generate

import (
	"fmt"
	"os"
	"path"
	"strings"

	beeLogger "github.com/cisordeng/bee/logger"
	"github.com/cisordeng/bee/logger/colors"
	"github.com/cisordeng/bee/utils"
)

var restOne= `package {{.package_name}}

import (
	"github.com/cisordeng/beego/xenon"

	b{{.PackageName}} "{{.app_name}}/business/{{.package_name}}"
)

type {{.ResourceName}} struct {
	xenon.RestResource
}

func init () {
	xenon.RegisterResource(new({{.ResourceName}}))
}

func (this *{{.ResourceName}}) Resource() string {
	return "{{.package_name}}.{{.resource_name}}"
}

func (this *{{.ResourceName}}) Params() map[string][]string {
	return map[string][]string{
		"GET":  []string{
			"id",
		},
		"PUT":  []string{
			"name",
		},
		"POST":  []string{
			"id",
			"name",
		},
		"DELETE":  []string{
			"id",
		},
	}
}

func (this *{{.ResourceName}}) Get() {
	bCtx := this.GetBusinessContext()

	id, _ := this.GetInt("id", 0)

	repository := b{{.PackageName}}.New{{.ResourceName}}Repository(bCtx)
	{{.resourceName}} := repository.Get{{.ResourceName}}ById(id)
	data := b{{.PackageName}}.Encode{{.ResourceName}}({{.resourceName}})
	this.ReturnJSON(data)
}

func (this *{{.ResourceName}}) Put() {
	bCtx := this.GetBusinessContext()

	name := this.GetString("name")

	{{.resourceName}} := b{{.ResourceName}}.New{{.ResourceName}}(bCtx, name)
	data := b{{.ResourceName}}.Encode{{.ResourceName}}({{.resourceName}})
	this.ReturnJSON(data)
}

func (this *{{.ResourceName}}) Post() {
	bCtx := this.GetBusinessContext()

	id, _ := this.GetInt("id", 0)
	name := this.GetString("name")

	repository := b{{.ResourceName}}.New{{.ResourceName}}Repository(bCtx)
	{{.resourceName}} := repository.Get{{.ResourceName}}ById(id)
	{{.resourceName}}.Update(name)
	data := b{{.ResourceName}}.Encode{{.ResourceName}}({{.resourceName}})
	this.ReturnJSON(data)
}

func (this *{{.ResourceName}}) Delete() {
	bCtx := this.GetBusinessContext()

	id, _ := this.GetInt("id", 0)

	repository := b{{.ResourceName}}.New{{.ResourceName}}Repository(bCtx)
	{{.resourceName}} := repository.Get{{.ResourceName}}ById(id)
	{{.resourceName}}.Delete()
	this.ReturnJSON(xenon.Map{})
}
`

var restComplex = `package {{.package_name}}

import (
	"github.com/cisordeng/beego/xenon"

	b{{.PackageName}} "{{.app_name}}/business/{{.package_name}}"
)

type {{.ResourceName}}s struct {
	xenon.RestResource
}

func init () {
	xenon.RegisterResource(new({{.ResourceName}}s))
}

func (this *{{.ResourceName}}s) Resource() string {
	return "{{.package_name}}.{{.resource_name}}s"
}

func (this *{{.ResourceName}}s) Params() map[string][]string {
	return map[string][]string{
		"GET":  []string{},
	}
}

func (this *{{.ResourceName}}s) Get() {
	bCtx := this.GetBusinessContext()

	page := this.GetPage()
	filters := this.GetFilters()
	orders := this.GetOrders()

	repository := b{{.PackageName}}.New{{.ResourceName}}Repository(bCtx)
	{{.resourceName}}s, pageInfo := repository.GetPaged{{.ResourceName}}s(page, filters, orders...)
	data := b{{.PackageName}}.EncodeMany{{.ResourceName}}({{.resourceName}}s)
	this.ReturnJSON(xenon.Map{
		"{{.resource_name}}s": data,
		"page_info": pageInfo.ToMap(),
	})
}

`

var businessEntity = `package {{.package_name}}

import (
	"context"

	"github.com/cisordeng/beego/xenon"

	m{{.PackageName}} "{{.app_name}}/model/{{.package_name}}"
)

type {{.ResourceName}} struct {
	xenon.Entity
	
	Id int
	Name string
	UpdatedAt xenon.Time
	CreatedAt xenon.Time
}

func init() {
}

func (this *{{.ResourceName}}) Update(name string) {
	params := xenon.Map{
		"name": name,
	}

	o := xenon.GetOrmFromContext(this.Ctx)
	qs := o.QueryTable(&m{{.ResourceName}}.{{.ResourceName}}{})
	_, err := qs.Filter(xenon.Map{
		"id": this.Id,
	}).Update(params)
	xenon.PanicNotNilError(err, "business:update failed", "update failed")
	this.Name = name
}

func (this *{{.ResourceName}}) Delete() {
	o := xenon.GetOrmFromContext(this.Ctx)
	qs := o.QueryTable(&m{{.ResourceName}}.{{.ResourceName}}{})
	_, err := qs.Filter(xenon.Map{
		"id": this.Id,
	}).Delete()
	xenon.PanicNotNilError(err, "business:delete failed", "delete failed")
}

func Init{{.ResourceName}}FromModel(ctx context.Context, model *m{{.PackageName}}.{{.ResourceName}}) *{{.ResourceName}} {
	instance := new({{.ResourceName}})
	instance.Ctx = ctx
	instance.Id = model.Id
	instance.Name = model.Name
	instance.UpdatedAt = xenon.NewTime(model.UpdatedAt)
	instance.CreatedAt = xenon.NewTime(model.CreatedAt)

	return instance
}

func New{{.ResourceName}}(ctx context.Context, name string) *{{.ResourceName}} {
	o := xenon.GetOrmFromContext(ctx)
	model := m{{.PackageName}}.{{.ResourceName}}{
		Name: name,
	}
	_, err := o.Insert(&model)
	xenon.PanicNotNilError(err)
	return Init{{.ResourceName}}FromModel(ctx, &model)
}

func New{{.ResourceName}}s(ctx context.Context, models []*m{{.PackageName}}.{{.ResourceName}}) []*{{.ResourceName}} {
	o := xenon.GetOrmFromContext(ctx)

	_, err := o.InsertMulti(len(models), models)
	xenon.PanicNotNilError(err, "{{.resource_name}}s:create failed", "创建失败")

	{{.resourceName}}s := make([]*{{.ResourceName}}, 0)
	for _, model := range models {
		{{.resourceName}}s = append({{.resourceName}}s, Init{{.ResourceName}}FromModel(ctx, model))
	}
	return {{.resourceName}}s
}
`

var businessRepository = `package {{.package_name}}

import (
	"context"

	"github.com/cisordeng/beego/xenon"

	m{{.PackageName}} "{{.app_name}}/model/{{.package_name}}"
)

type {{.ResourceName}}Repository struct {
	xenon.Repository
}

func New{{.ResourceName}}Repository(ctx context.Context) *{{.ResourceName}}Repository {
	repository := new({{.ResourceName}}Repository)
	repository.Ctx = ctx
	return repository
}

func (this *{{.ResourceName}}Repository) GetOne{{.ResourceName}}(filters xenon.Map) *{{.ResourceName}} {
	o := xenon.GetOrmFromContext(this.Ctx)
	qs := o.QueryTable(&m{{.PackageName}}.{{.ResourceName}}{})

	var model m{{.PackageName}}.{{.ResourceName}}
	if len(filters) > 0 {
		qs = qs.Filter(filters)
	}

	err := qs.One(&model)
	xenon.PanicNotNilError(err, "raise:{{.resource_name}}:not_exits", "{{.resource_name}}不存在")
	return Init{{.ResourceName}}FromModel(this.Ctx, &model)
}

func (this *{{.ResourceName}}Repository) Get{{.ResourceName}}s(filters xenon.Map, orderExprs ...string ) []*{{.ResourceName}} {
	o := xenon.GetOrmFromContext(this.Ctx)
	qs := o.QueryTable(&m{{.PackageName}}.{{.ResourceName}}{})

	var models []*m{{.PackageName}}.{{.ResourceName}}
	if len(filters) > 0 {
		qs = qs.Filter(filters)
	}
	if len(orderExprs) > 0 {
		qs = qs.OrderBy(orderExprs...)
	}

	_, err := qs.All(&models)
	xenon.PanicNotNilError(err)


	{{.resourceName}}s := make([]*{{.ResourceName}}, 0)
	for _, model := range models {
		{{.resourceName}}s = append({{.resourceName}}s, Init{{.ResourceName}}FromModel(this.Ctx, model))
	}
	return {{.resourceName}}s
}

func (this *{{.ResourceName}}Repository) GetPaged{{.ResourceName}}s(page *xenon.Paginator, filters xenon.Map, orderExprs ...string ) ([]*{{.ResourceName}}, xenon.PageInfo) {
	o := xenon.GetOrmFromContext(this.Ctx)
	qs := o.QueryTable(&m{{.PackageName}}.{{.ResourceName}}{})

	var models []*m{{.PackageName}}.{{.ResourceName}}
	if len(filters) > 0 {
		qs = qs.Filter(filters)
	}
	if len(orderExprs) > 0 {
		qs = qs.OrderBy(orderExprs...)
	}

	pageInfo, err := xenon.Paginate(qs, page, &models)
	xenon.PanicNotNilError(err)

	{{.resourceName}}s := make([]*{{.ResourceName}}, 0)
	for _, model := range models {
		{{.resourceName}}s = append({{.resourceName}}s, Init{{.ResourceName}}FromModel(this.Ctx, model))
	}
	return {{.resourceName}}s, pageInfo
}

func (this *{{.ResourceName}}Repository) Get{{.ResourceName}}ById(id int) *{{.ResourceName}} {
	return this.GetOne{{.ResourceName}}(xenon.Map{
		"id": id,
	})
}
`

var businessEncode = `package {{.package_name}}
import (
	"github.com/cisordeng/beego/xenon"
)

func Encode{{.ResourceName}}({{.resourceName}} *{{.ResourceName}}) xenon.Map {
	if {{.resourceName}} == nil {
		return nil
	}

	map{{.ResourceName}} := xenon.Map{
		"id": {{.resourceName}}.Id,
		"name": {{.resourceName}}.Name,
		"updated_at": {{.resourceName}}.UpdatedAt.Format(),
		"created_at": {{.resourceName}}.CreatedAt.Format(),
	}
	return map{{.ResourceName}}
}


func EncodeMany{{.ResourceName}}({{.resourceName}}s []*{{.ResourceName}}) []xenon.Map {
	map{{.ResourceName}}s := make([]xenon.Map, 0)
	for _, {{.resourceName}} := range {{.resourceName}}s {
		map{{.ResourceName}}s = append(map{{.ResourceName}}s, Encode{{.ResourceName}}({{.resourceName}}))
	}
	return map{{.ResourceName}}s
}
`

var model = `package {{.package_name}}

import (
	"time"
	
	"github.com/cisordeng/beego/orm"
)

type {{.ResourceName}} struct {
	Id int
	Name string
	UpdatedAt time.Time ` + "`orm:\"auto_now;type(datetime)\"`" + `
	CreatedAt time.Time ` + "`orm:\"auto_now_add;type(datetime)\"`" + `
}

func (this *{{.ResourceName}}) TableName() string {
	return "{{.package_name}}_{{.resource_name}}"
}

func init() {
	orm.RegisterModel(new({{.ResourceName}}))
}
`

func GenerateResource(cname, currpath string) {
	w := colors.NewColorWriter(os.Stdout)

	inGoPath := ""
	for _, goPath := range utils.GetGOPATHs() {
		if strings.Contains(currpath, goPath) {
			inGoPath = goPath
			break
		}
	}
	if inGoPath == "" {
		beeLogger.Log.Fatal("Wrong generate resource command, current path is not $GOPATH")
	}
	appName := strings.Split(currpath[len(inGoPath) + 1:], "/")[1]
	cname = strings.Replace(cname, ".", "/", -1)
	p, f := path.Split(cname)
	resourceName := strings.Title(f)
	packageName := ""

	if p != "" {
		i := strings.LastIndex(p[:len(p)-1], "/")
		packageName = p[i+1 : len(p)-1]
	} else {
		beeLogger.Log.Fatal("Wrong generate resource command, it should like [bee generate resource package/resource]")
	}

	beeLogger.Log.Infof("Using '%s' as resource name", utils.CamelString(resourceName))
	beeLogger.Log.Infof("Using '%s' as package name", packageName)

	// rest
	restPath := path.Join(currpath, "rest", packageName)
	os.MkdirAll(restPath, 0755)
	fmt.Fprintf(w, "\t%s%screate%s\t %s%s\n", "\x1b[32m", "\x1b[1m", "\x1b[21m", path.Join(restPath, fmt.Sprintf("%s.go", strings.ToLower(resourceName))), "\x1b[0m")
	utils.WriteToFile(path.Join(restPath, fmt.Sprintf("%s.go", strings.ToLower(resourceName))),
		replaceTpl(restOne, appName, packageName, strings.ToLower(resourceName)))

	fmt.Fprintf(w, "\t%s%screate%s\t %s%s\n", "\x1b[32m", "\x1b[1m", "\x1b[21m", path.Join(restPath, fmt.Sprintf("%ss.go", strings.ToLower(resourceName))), "\x1b[0m")
	utils.WriteToFile(path.Join(restPath, fmt.Sprintf("%ss.go", strings.ToLower(resourceName))),
		replaceTpl(restComplex, appName, packageName, strings.ToLower(resourceName)))

	// business
	businessPath := path.Join(currpath, "business", packageName)
	os.MkdirAll(businessPath, 0755)
	fmt.Fprintf(w, "\t%s%screate%s\t %s%s\n", "\x1b[32m", "\x1b[1m", "\x1b[21m", path.Join(businessPath, fmt.Sprintf("%s.go", strings.ToLower(resourceName))), "\x1b[0m")
	utils.WriteToFile(path.Join(businessPath, fmt.Sprintf("%s.go", strings.ToLower(resourceName))),
		replaceTpl(businessEntity, appName, packageName, strings.ToLower(resourceName)))

	fmt.Fprintf(w, "\t%s%screate%s\t %s%s\n", "\x1b[32m", "\x1b[1m", "\x1b[21m", path.Join(businessPath, fmt.Sprintf("%s_repository.go", strings.ToLower(resourceName))), "\x1b[0m")
	utils.WriteToFile(path.Join(businessPath, fmt.Sprintf("%s_repository.go", strings.ToLower(resourceName))),
		replaceTpl(businessRepository, appName, packageName, strings.ToLower(resourceName)))

	fmt.Fprintf(w, "\t%s%screate%s\t %s%s\n", "\x1b[32m", "\x1b[1m", "\x1b[21m", path.Join(businessPath, fmt.Sprintf("encode_%s.go", strings.ToLower(resourceName))), "\x1b[0m")
	utils.WriteToFile(path.Join(businessPath, fmt.Sprintf("encode_%s.go", strings.ToLower(resourceName))),
		replaceTpl(businessEncode, appName, packageName, strings.ToLower(resourceName)))

	// model
	modelPath := path.Join(currpath, "model", packageName)
	os.MkdirAll(modelPath, 0755)
	fmt.Fprintf(w, "\t%s%screate%s\t %s%s\n", "\x1b[32m", "\x1b[1m", "\x1b[21m", path.Join(modelPath, fmt.Sprintf("%s.go", strings.ToLower(resourceName))), "\x1b[0m")
	utils.WriteToFile(path.Join(modelPath, fmt.Sprintf("%s.go", strings.ToLower(resourceName))),
		replaceTpl(model, appName, packageName, strings.ToLower(resourceName)))
}

func replaceTpl(tpl string, app string, package_name string, resource_name string) string {
	PackageName := utils.CamelCase(package_name)
	packageName := string(package_name[0]) + PackageName[1:]

	ResourceName := utils.CamelCase(resource_name)
	resourceName := string(resource_name[0]) + ResourceName[1:]

	a := strings.Replace(tpl, "{{.app_name}}", app, -1)
	p := strings.Replace(strings.Replace(strings.Replace(a, "{{.package_name}}", package_name, -1), "{{.packageName}}", packageName, -1), "{{.PackageName}}", PackageName, -1)
	return strings.Replace(strings.Replace(strings.Replace(p, "{{.resource_name}}", resource_name, -1), "{{.resourceName}}", resourceName, -1), "{{.ResourceName}}", ResourceName, -1)
}
