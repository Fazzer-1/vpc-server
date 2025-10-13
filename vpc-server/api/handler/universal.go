package handler

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"vpc-server/model"
	"vpc-server/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UniversalHandler 通用Handler，可处理任意资源的CRUD
type UniversalHandler struct {
	resourceName  string        // 资源名称
	createReqType reflect.Type  // 创建请求结构体类型
	updateReqType reflect.Type  // 更新请求结构体类型
	responseType  reflect.Type  // 响应结构体类型
	serviceVal    reflect.Value // 服务实例（如 NetworkService）
}

// NewUniversalHandler 根据资源配置创建通用Handler
func NewUniversalHandler(cfg ResourceConfig) (*UniversalHandler, error) {
	// 1. 解析创建请求结构体类型（如 model.CreateNetworkRequest）
	createReqType, err := parseType(cfg.Model.CreateRequest)
	if err != nil {
		return nil, fmt.Errorf("解析createRequest类型失败: %v", err)
	}

	// 2. 解析更新请求结构体类型（如 model.UpdateNetworkRequest）
	updateReqType, err := parseType(cfg.Model.UpdateRequest)
	if err != nil {
		return nil, fmt.Errorf("解析updateRequest类型失败: %v", err)
	}

	// 3. 解析响应结构体类型（如 model.NetworkResponse）
	responseType, err := parseType(cfg.Model.Response)
	if err != nil {
		return nil, fmt.Errorf("解析response类型失败: %v", err)
	}

	// 4. 获取服务实例（如 service.NetworkServiceInstance）
	serviceVal, err := getServiceInstance(cfg.Service)
	if err != nil {
		return nil, fmt.Errorf("获取服务实例失败: %v", err)
	}

	return &UniversalHandler{
		resourceName:  cfg.Name,
		createReqType: createReqType,
		updateReqType: updateReqType,
		responseType:  responseType,
		serviceVal:    serviceVal,
	}, nil
}

// Create 通用创建资源方法（反射实现）
func (h *UniversalHandler) Create(c *gin.Context) {
	// 1. 动态创建请求实例（如 new(model.CreateNetworkRequest)）
	reqInstance := reflect.New(h.createReqType).Interface()

	// 2. 绑定请求JSON到实例
	if err := c.ShouldBindJSON(reqInstance); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. 调用服务的Create方法（如 networkService.CreateNetwork(req)）
	serviceMethod := h.serviceVal.MethodByName("Create" + strings.Title(h.resourceName))
	if !serviceMethod.IsValid() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务缺少Create方法"})
		return
	}

	// 调用服务方法
	args := []reflect.Value{reflect.ValueOf(reqInstance).Elem()}
	results := serviceMethod.Call(args)
	if len(results) != 2 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务方法返回值格式错误"})
		return
	}

	// 解析返回值（资源实例和错误）
	resourceVal := results[0]
	errVal := results[1]
	if !errVal.IsNil() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": errVal.Interface().(error).Error()})
		return
	}

	// 4. 转换为响应结构体
	response := h.convertToResponse(resourceVal.Interface())
	c.JSON(http.StatusCreated, response)
}

// Update 通用更新资源方法（反射实现）
func (h *UniversalHandler) Update(c *gin.Context) {
	id := c.Param("id")

	// 1. 动态创建更新请求实例（如 new(model.UpdateNetworkRequest)）
	reqInstance := reflect.New(h.updateReqType).Interface()

	// 2. 绑定请求JSON到实例
	if err := c.ShouldBindJSON(reqInstance); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. 调用服务的Update方法（如 networkService.UpdateNetwork(id, req)）
	serviceMethod := h.serviceVal.MethodByName("Update" + strings.Title(h.resourceName))
	if !serviceMethod.IsValid() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务缺少Update方法"})
		return
	}

	// 调用服务方法（参数：ID和更新请求）
	args := []reflect.Value{reflect.ValueOf(id), reflect.ValueOf(reqInstance).Elem()}
	results := serviceMethod.Call(args)

	// 检查返回值数量（Update方法通常返回error或(资源实例, error)）
	if len(results) == 1 {
		// 如果只有一个返回值，应该是error
		errVal := results[0]
		if !errVal.IsNil() {
			if errVal.Interface().(error) == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": h.resourceName + "不存在"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": errVal.Interface().(error).Error()})
			return
		}
		// 更新成功，返回200状态码
		c.Status(http.StatusOK)
		return
	} else if len(results) == 2 {
		// 如果有两个返回值，应该是(资源实例, error)
		resourceVal := results[0]
		errVal := results[1]
		if !errVal.IsNil() {
			if errVal.Interface().(error) == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": h.resourceName + "不存在"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": errVal.Interface().(error).Error()})
			return
		}

		// 转换为响应结构体并返回
		response := h.convertToResponse(resourceVal.Interface())
		c.JSON(http.StatusOK, response)
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务方法返回值格式错误"})
	}
}

// Get 通用获取资源详情方法（反射实现）
func (h *UniversalHandler) Get(c *gin.Context) {
	id := c.Param("id")

	// 调用服务的Get方法（如 networkService.GetNetwork(id)）
	serviceMethod := h.serviceVal.MethodByName("Get" + strings.Title(h.resourceName))
	if !serviceMethod.IsValid() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务缺少Get方法"})
		return
	}
	results := serviceMethod.Call([]reflect.Value{reflect.ValueOf(id)})
	if len(results) != 2 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务方法返回值格式错误"})
		return
	}
	resourceVal := results[0]
	errVal := results[1]
	if !errVal.IsNil() {
		if errVal.Interface().(error) == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": h.resourceName + "不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": errVal.Interface().(error).Error()})
		return
	}

	// 转换为响应结构体
	response := h.convertToResponse(resourceVal.Interface())
	c.JSON(http.StatusOK, response)
}

// List 通用获取资源列表方法（反射实现）
func (h *UniversalHandler) List(c *gin.Context) {
	// 调用服务的List方法（如 networkService.ListNetworks()）
	serviceMethod := h.serviceVal.MethodByName("List" + strings.Title(h.resourceName) + "s")
	if !serviceMethod.IsValid() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务缺少List方法"})
		return
	}
	results := serviceMethod.Call(nil)
	if len(results) != 2 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务方法返回值格式错误"})
		return
	}
	resourcesVal := results[0]
	errVal := results[1]
	if !errVal.IsNil() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": errVal.Interface().(error).Error()})
		return
	}

	// 转换列表为响应结构体列表
	response := h.convertSliceToResponse(resourcesVal.Interface())
	c.JSON(http.StatusOK, response)
}

// Delete 通用删除资源方法（反射实现）
func (h *UniversalHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	// 调用服务的Delete方法（如 networkService.DeleteNetwork(id)）
	serviceMethod := h.serviceVal.MethodByName("Delete" + strings.Title(h.resourceName))
	if !serviceMethod.IsValid() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务缺少Delete方法"})
		return
	}
	results := serviceMethod.Call([]reflect.Value{reflect.ValueOf(id)})
	if len(results) != 1 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务方法返回值格式错误"})
		return
	}
	errVal := results[0]
	if !errVal.IsNil() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": errVal.Interface().(error).Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// 工具函数：将资源实例转换为响应结构体
func (h *UniversalHandler) convertToResponse(resource interface{}) interface{} {
	response := reflect.New(h.responseType).Interface()
	resourceVal := reflect.ValueOf(resource)
	responseVal := reflect.ValueOf(response).Elem()

	// 如果resource是指针，获取其指向的值
	if resourceVal.Kind() == reflect.Ptr {
		resourceVal = resourceVal.Elem()
	}

	// 确保resourceVal是结构体类型
	if resourceVal.Kind() != reflect.Struct {
		return response
	}

	for i := 0; i < h.responseType.NumField(); i++ {
		fieldName := h.responseType.Field(i).Name
		sourceField := resourceVal.FieldByName(fieldName)
		if sourceField.IsValid() {
			responseVal.Field(i).Set(sourceField)
		}
	}
	return response
}

// 工具函数：将资源切片转换为响应结构体切片
func (h *UniversalHandler) convertSliceToResponse(resource interface{}) interface{} {
	resourceVal := reflect.ValueOf(resource)

	// 如果resource是指针，获取其指向的值
	if resourceVal.Kind() == reflect.Ptr {
		resourceVal = resourceVal.Elem()
	}

	// 确保resourceVal是切片类型
	if resourceVal.Kind() != reflect.Slice {
		return nil
	}

	// 创建响应切片
	listLen := resourceVal.Len()
	responseSlice := reflect.MakeSlice(reflect.SliceOf(h.responseType), listLen, listLen)

	// 遍历切片中的每个元素并转换
	for i := 0; i < listLen; i++ {
		item := resourceVal.Index(i).Interface()
		responseItem := h.convertToResponse(item)
		responseSlice.Index(i).Set(reflect.ValueOf(responseItem).Elem())
	}

	return responseSlice.Interface()
}

// 工具函数：解析类型
func parseType(typeStr string) (reflect.Type, error) {
	switch typeStr {
	case "model.CreateNetworkRequest":
		return reflect.TypeOf(model.CreateNetworkRequest{}), nil
	case "model.UpdateNetworkRequest":
		return reflect.TypeOf(model.UpdateNetworkRequest{}), nil
	case "model.NetworkResponse":
		return reflect.TypeOf(model.NetworkResponse{}), nil
	case "model.CreateSubnetRequest":
		return reflect.TypeOf(model.CreateSubnetRequest{}), nil
	case "model.UpdateSubnetRequest":
		return reflect.TypeOf(model.UpdateSubnetRequest{}), nil
	case "model.SubnetResponse":
		return reflect.TypeOf(model.SubnetResponse{}), nil
	default:
		return nil, errors.New("未知类型: " + typeStr)
	}
}

// 工具函数：获取服务实例
func getServiceInstance(serviceVarStr string) (reflect.Value, error) {
	switch serviceVarStr {
	case "service.NetworkServiceInstance":
		return reflect.ValueOf(service.NetworkServiceInstance), nil
	case "service.SubnetServiceInstance":
		return reflect.ValueOf(service.SubnetServiceInstance), nil
	default:
		return reflect.Value{}, errors.New("未知服务变量: " + serviceVarStr)
	}
}
