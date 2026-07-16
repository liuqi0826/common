package webgpu

import "fmt"

// NegotiateDeviceLimits 按 WebGPU requiredLimits 规则，对照 Adapter 支持的限制进行协商。
// 未指定的 required 字段保留 DefaultLimits；凡有限的 required 字段必须 <= supported。
func NegotiateDeviceLimits(supported Limits, required *Limits) (Limits, error) {
	out := DefaultLimits()
	if required == nil {
		return out, nil
	}
	if err := applyRequiredU32(&out.MaxTextureDimension1D, required.MaxTextureDimension1D, supported.MaxTextureDimension1D, "maxTextureDimension1D"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxTextureDimension2D, required.MaxTextureDimension2D, supported.MaxTextureDimension2D, "maxTextureDimension2D"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxTextureDimension3D, required.MaxTextureDimension3D, supported.MaxTextureDimension3D, "maxTextureDimension3D"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxTextureArrayLayers, required.MaxTextureArrayLayers, supported.MaxTextureArrayLayers, "maxTextureArrayLayers"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxBindGroups, required.MaxBindGroups, supported.MaxBindGroups, "maxBindGroups"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxBindGroupsPlusVertexBuffers, required.MaxBindGroupsPlusVertexBuffers, supported.MaxBindGroupsPlusVertexBuffers, "maxBindGroupsPlusVertexBuffers"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxBindingsPerBindGroup, required.MaxBindingsPerBindGroup, supported.MaxBindingsPerBindGroup, "maxBindingsPerBindGroup"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxDynamicUniformBuffersPerPipelineLayout, required.MaxDynamicUniformBuffersPerPipelineLayout, supported.MaxDynamicUniformBuffersPerPipelineLayout, "maxDynamicUniformBuffersPerPipelineLayout"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxDynamicStorageBuffersPerPipelineLayout, required.MaxDynamicStorageBuffersPerPipelineLayout, supported.MaxDynamicStorageBuffersPerPipelineLayout, "maxDynamicStorageBuffersPerPipelineLayout"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxSampledTexturesPerShaderStage, required.MaxSampledTexturesPerShaderStage, supported.MaxSampledTexturesPerShaderStage, "maxSampledTexturesPerShaderStage"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxSamplersPerShaderStage, required.MaxSamplersPerShaderStage, supported.MaxSamplersPerShaderStage, "maxSamplersPerShaderStage"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxStorageBuffersPerShaderStage, required.MaxStorageBuffersPerShaderStage, supported.MaxStorageBuffersPerShaderStage, "maxStorageBuffersPerShaderStage"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxStorageTexturesPerShaderStage, required.MaxStorageTexturesPerShaderStage, supported.MaxStorageTexturesPerShaderStage, "maxStorageTexturesPerShaderStage"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxUniformBuffersPerShaderStage, required.MaxUniformBuffersPerShaderStage, supported.MaxUniformBuffersPerShaderStage, "maxUniformBuffersPerShaderStage"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU64(&out.MaxUniformBufferBindingSize, required.MaxUniformBufferBindingSize, supported.MaxUniformBufferBindingSize, "maxUniformBufferBindingSize"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU64(&out.MaxStorageBufferBindingSize, required.MaxStorageBufferBindingSize, supported.MaxStorageBufferBindingSize, "maxStorageBufferBindingSize"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MinUniformBufferOffsetAlignment, required.MinUniformBufferOffsetAlignment, supported.MinUniformBufferOffsetAlignment, "minUniformBufferOffsetAlignment"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MinStorageBufferOffsetAlignment, required.MinStorageBufferOffsetAlignment, supported.MinStorageBufferOffsetAlignment, "minStorageBufferOffsetAlignment"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxVertexBuffers, required.MaxVertexBuffers, supported.MaxVertexBuffers, "maxVertexBuffers"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU64(&out.MaxBufferSize, required.MaxBufferSize, supported.MaxBufferSize, "maxBufferSize"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxVertexAttributes, required.MaxVertexAttributes, supported.MaxVertexAttributes, "maxVertexAttributes"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxVertexBufferArrayStride, required.MaxVertexBufferArrayStride, supported.MaxVertexBufferArrayStride, "maxVertexBufferArrayStride"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxInterStageShaderVariables, required.MaxInterStageShaderVariables, supported.MaxInterStageShaderVariables, "maxInterStageShaderVariables"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxColorAttachments, required.MaxColorAttachments, supported.MaxColorAttachments, "maxColorAttachments"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxColorAttachmentBytesPerSample, required.MaxColorAttachmentBytesPerSample, supported.MaxColorAttachmentBytesPerSample, "maxColorAttachmentBytesPerSample"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxComputeWorkgroupStorageSize, required.MaxComputeWorkgroupStorageSize, supported.MaxComputeWorkgroupStorageSize, "maxComputeWorkgroupStorageSize"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxComputeInvocationsPerWorkgroup, required.MaxComputeInvocationsPerWorkgroup, supported.MaxComputeInvocationsPerWorkgroup, "maxComputeInvocationsPerWorkgroup"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxComputeWorkgroupSizeX, required.MaxComputeWorkgroupSizeX, supported.MaxComputeWorkgroupSizeX, "maxComputeWorkgroupSizeX"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxComputeWorkgroupSizeY, required.MaxComputeWorkgroupSizeY, supported.MaxComputeWorkgroupSizeY, "maxComputeWorkgroupSizeY"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxComputeWorkgroupSizeZ, required.MaxComputeWorkgroupSizeZ, supported.MaxComputeWorkgroupSizeZ, "maxComputeWorkgroupSizeZ"); err != nil {
		return Limits{}, err
	}
	if err := applyRequiredU32(&out.MaxComputeWorkgroupsPerDimension, required.MaxComputeWorkgroupsPerDimension, supported.MaxComputeWorkgroupsPerDimension, "maxComputeWorkgroupsPerDimension"); err != nil {
		return Limits{}, err
	}
	return out, nil
}

// applyRequiredU32：req==0 表示未指定（保留 *dst 中的默认值）。
// 对齐：required 必须 >= supported 最小值（supported 为 Adapter 的最小对齐）。
func applyRequiredU32(dst *uint32, req, supported uint32, name string) error {
	if req == 0 {
		return nil
	}
	switch name {
	case "minUniformBufferOffsetAlignment", "minStorageBufferOffsetAlignment":
		// 更大对齐更严格；required 必须 >= Adapter 最小值且为 2 的幂。
		if supported != 0 && req < supported {
			return fmt.Errorf("webgpu: requiredLimits.%s (%d) < adapter (%d)", name, req, supported)
		}
		*dst = req
		return nil
	}
	if supported != 0 && req > supported {
		return fmt.Errorf("webgpu: requiredLimits.%s (%d) > adapter (%d)", name, req, supported)
	}
	*dst = req
	return nil
}

func applyRequiredU64(dst *uint64, req, supported uint64, name string) error {
	if req == 0 {
		return nil
	}
	if supported != 0 && req > supported {
		return fmt.Errorf("webgpu: requiredLimits.%s (%d) > adapter (%d)", name, req, supported)
	}
	*dst = req
	return nil
}
