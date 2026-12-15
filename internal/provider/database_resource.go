package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	database "github.com/syseleven/sys11dbaas-sdk/database/v2"
)

const resourceSynced = "Synced"

type MaintenanceWindowModel struct {
	DayOfWeek   types.Int64 `tfsdk:"day_of_week"`
	StartHour   types.Int64 `tfsdk:"start_hour"`
	StartMinute types.Int64 `tfsdk:"start_minute"`
}

func (m MaintenanceWindowModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"day_of_week":  types.Int64Type,
		"start_hour":   types.Int64Type,
		"start_minute": types.Int64Type,
	}
}

type ScheduleModel struct {
	Hour   types.Int64 `tfsdk:"hour"`
	Minute types.Int64 `tfsdk:"minute"`
}

func (m ScheduleModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"hour":   types.Int64Type,
		"minute": types.Int64Type,
	}
}

type ScheduledBackupsModel struct {
	Retention types.Int64  `tfsdk:"retention"`
	Schedule  types.Object `tfsdk:"schedule"`
}

func (m ScheduledBackupsModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"retention": types.Int64Type,
		"schedule": types.ObjectType{
			AttrTypes: ScheduleModel{}.AttributeTypes(),
		},
	}
}

type RecoveryModel struct {
	Exclusive  types.Bool   `tfsdk:"exclusive"`
	Source     types.String `tfsdk:"source"`
	TargetLsn  types.String `tfsdk:"target_lsn"`
	TargetName types.String `tfsdk:"target_name"`
	TargetTime types.String `tfsdk:"target_time"`
	TargetXid  types.String `tfsdk:"target_xid"`
}

func (m RecoveryModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"exclusive":   types.BoolType,
		"source":      types.StringType,
		"target_lsn":  types.StringType,
		"target_name": types.StringType,
		"target_time": types.StringType,
		"target_xid":  types.StringType,
	}
}

type PublicNetworkingModel struct {
	Enabled      types.Bool   `tfsdk:"enabled"`
	AllowedCIDRs types.List   `tfsdk:"allowed_cidrs"`
	Hostname     types.String `tfsdk:"hostname"`
	IPAddress    types.String `tfsdk:"ip_address"`
}

func (m PublicNetworkingModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"allowed_cidrs": types.ListType{
			ElemType: types.StringType,
		},
		"hostname":   types.StringType,
		"ip_address": types.StringType,
	}
}

type PrivateNetworkingModel struct {
	Enabled          types.Bool   `tfsdk:"enabled"`
	AllowedCIDRs     types.List   `tfsdk:"allowed_cidrs"`
	SharedSubnetCIDR types.String `tfsdk:"shared_subnet_cidr"`
	Hostname         types.String `tfsdk:"hostname"`
	IPAddress        types.String `tfsdk:"ip_address"`
	SharedSubnetID   types.String `tfsdk:"shared_subnet_id"`
	SharedNetworkID  types.String `tfsdk:"shared_network_id"`
}

func (m PrivateNetworkingModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"allowed_cidrs": types.ListType{
			ElemType: types.StringType,
		},
		"shared_subnet_cidr": types.StringType,
		"hostname":           types.StringType,
		"ip_address":         types.StringType,
		"shared_subnet_id":   types.StringType,
		"shared_network_id":  types.StringType,
	}
}

type ApplicationConfigModel struct {
	Instances             types.Int64  `tfsdk:"instances"`
	Password              types.String `tfsdk:"password"`
	Recovery              types.Object `tfsdk:"recovery"`
	ScheduledBackups      types.Object `tfsdk:"scheduled_backups"`
	PrivateNetworking     types.Object `tfsdk:"private_networking"`
	PublicNetworking      types.Object `tfsdk:"public_networking"`
	ApplicationConfigType types.String `tfsdk:"type"`
	Version               types.String `tfsdk:"version"`
	Features              types.Map    `tfsdk:"features"`
	Parameters            types.Object `tfsdk:"parameters"`
}

func (m ApplicationConfigModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"instances": types.Int64Type,
		"password":  types.StringType,
		"recovery": types.ObjectType{
			AttrTypes: RecoveryModel{}.AttributeTypes(),
		},
		"scheduled_backups": types.ObjectType{
			AttrTypes: ScheduledBackupsModel{}.AttributeTypes(),
		},
		"private_networking": types.ObjectType{
			AttrTypes: PrivateNetworkingModel{}.AttributeTypes(),
		},
		"public_networking": types.ObjectType{
			AttrTypes: PublicNetworkingModel{}.AttributeTypes(),
		},
		"type":    types.StringType,
		"version": types.StringType,
		"features": types.MapType{
			ElemType: types.StringType,
		},
		"parameters": types.ObjectType{
			AttrTypes: PostgreSQLParametersModel{}.AttributeTypes(),
		},
	}
}

type ServiceConfigModel struct {
	Disksize          types.Int64  `tfsdk:"disksize"`
	Flavor            types.String `tfsdk:"flavor"`
	MaintenanceWindow types.Object `tfsdk:"maintenance_window"`
	Region            types.String `tfsdk:"region"`
	ServiceConfigType types.String `tfsdk:"type"`
}

func (m ServiceConfigModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"disksize": types.Int64Type,
		"flavor":   types.StringType,
		"maintenance_window": types.ObjectType{
			AttrTypes: MaintenanceWindowModel{}.AttributeTypes(),
		},
		"region": types.StringType,
		"type":   types.StringType,
	}
}

type PostgreSQLParametersModel struct {
	LogConnections    types.Bool  `tfsdk:"log_connections"`
	LogDisconnections types.Bool  `tfsdk:"log_disconnections"`
	MaxConnections    types.Int64 `tfsdk:"max_connections"`
}

func (m PostgreSQLParametersModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"log_connections":    types.BoolType,
		"log_disconnections": types.BoolType,
		"max_connections":    types.Int64Type,
	}
}

type DatabaseModel struct {
	ApplicationConfig types.Object      `tfsdk:"application_config"`
	CreatedAt         timetypes.RFC3339 `tfsdk:"created_at"`
	CreatedBy         types.String      `tfsdk:"created_by"`
	Description       types.String      `tfsdk:"description"`
	LastModifiedAt    timetypes.RFC3339 `tfsdk:"last_modified_at"`
	LastModifiedBy    types.String      `tfsdk:"last_modified_by"`
	Name              types.String      `tfsdk:"name"`
	ServiceConfig     types.Object      `tfsdk:"service_config"`
	Status            types.String      `tfsdk:"status"`
	Phase             types.String      `tfsdk:"phase"`
	ResourceStatus    types.String      `tfsdk:"resource_status"`
	Uuid              types.String      `tfsdk:"uuid"`
}

// resource

type DatabaseResource struct {
	client          *database.TypedClient
	project         types.String
	organization    types.String
	region          types.String
	waitForCreation types.Bool
}

func NewDatabaseResource() resource.Resource {
	return &DatabaseResource{}
}

// Metadata returns the resource type name.
func (r *DatabaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

// Configure adds the provider configured client to the resource.
func (r *DatabaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerData, ok := req.ProviderData.(*sys11DBaaSProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *sys11DBaaSProviderData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = providerData.client.V2()
	r.organization = providerData.organization
	r.project = providerData.project
	r.region = providerData.region
	r.waitForCreation = providerData.waitForCreation
}

func (r DatabaseResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		// ensure at least one set of network configuration is set
		resourcevalidator.AtLeastOneOf(
			path.MatchRoot("application_config").AtName("public_networking"),
			path.MatchRoot("application_config").AtName("private_networking"),
		),

		// only one recovery target is allowed
		resourcevalidator.Conflicting(
			path.MatchRoot("application_config").AtName("recovery").AtName("target_lsn"),
			path.MatchRoot("application_config").AtName("recovery").AtName("target_name"),
			path.MatchRoot("application_config").AtName("recovery").AtName("target_time"),
			path.MatchRoot("application_config").AtName("recovery").AtName("target_xid"),
		),
	}
}

func (r *DatabaseResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	regionPath := path.Root("service_config").AtName("region")

	var target types.String
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, regionPath, &target)...)
	if res.Diagnostics.HasError() {
		return
	}

	if target.IsNull() || target.IsUnknown() {
		if r.region.ValueString() == "" {
			res.Diagnostics.AddAttributeError(
				regionPath,
				"Missing Region Configuration",
				"Region was omitted in the resource configuration and no default region was configured at the provider level.",
			)
			return
		}

		// Set the region to the provider's configured region
		res.Diagnostics.Append(res.Plan.SetAttribute(ctx, regionPath, r.region)...)
		if res.Diagnostics.HasError() {
			return
		}
	}
}

// Read resource information.
func (r *DatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state DatabaseModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var err error
	var response database.PostgreSQLGetResponse
	for {
		response, err = r.client.GetPostgreSQL(ctx, r.organization.ValueString(), r.project.ValueString(), state.Uuid.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error reading database",
				"Could not read database, unexpected error: "+err.Error(),
			)
			return
		}
		if response.Status == database.StateReady && response.ResourceStatus == resourceSynced {
			break
		}
		select {
		case <-ctx.Done():
			return
		default:
			time.Sleep(30 * time.Second)
		}
	}

	diags = psqlGetResponseToModel(ctx, response, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = removeUnsetNetworkingBlocksDuringRead(ctx, req.State, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set refreshed state
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

// Create resource.
func (r *DatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var plan DatabaseModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var applicationConfig ApplicationConfigModel
	diags = plan.ApplicationConfig.As(ctx, &applicationConfig, basetypes.ObjectAsOptions{})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var privateNetworking *database.PostgreSQLPrivateNetworking
	if !applicationConfig.PrivateNetworking.IsNull() && !applicationConfig.PrivateNetworking.IsUnknown() {
		var privateNetworkingModel PrivateNetworkingModel
		diags = applicationConfig.PrivateNetworking.As(ctx, &privateNetworkingModel, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		var privateAllowedCidrs []string
		if !privateNetworkingModel.AllowedCIDRs.IsNull() && !privateNetworkingModel.AllowedCIDRs.IsUnknown() {
			diags = privateNetworkingModel.AllowedCIDRs.ElementsAs(ctx, &privateAllowedCidrs, false)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
		}

		privateNetworking = &database.PostgreSQLPrivateNetworking{
			AllowedCidrs:     &privateAllowedCidrs,
			Enabled:          privateNetworkingModel.Enabled.ValueBoolPointer(),
			Hostname:         privateNetworkingModel.Hostname.ValueStringPointer(),
			IpAddress:        privateNetworkingModel.IPAddress.ValueStringPointer(),
			SharedNetworkId:  privateNetworkingModel.SharedNetworkID.ValueStringPointer(),
			SharedSubnetCidr: privateNetworkingModel.SharedSubnetCIDR.ValueStringPointer(),
			SharedSubnetId:   privateNetworkingModel.SharedSubnetID.ValueStringPointer(),
		}
	}

	var publicNetworking *database.PostgreSQLPublicNetworking
	tflog.Debug(ctx, "trying to create with public networking set to", map[string]any{"public_networking": applicationConfig.PublicNetworking})
	if !applicationConfig.PublicNetworking.IsNull() && !applicationConfig.PublicNetworking.IsUnknown() {
		var publicNetworkingModel PublicNetworkingModel
		diags = applicationConfig.PublicNetworking.As(ctx, &publicNetworkingModel, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		var publicAllowedCidrs []string
		if !publicNetworkingModel.AllowedCIDRs.IsNull() && !publicNetworkingModel.AllowedCIDRs.IsUnknown() {
			diags = publicNetworkingModel.AllowedCIDRs.ElementsAs(ctx, &publicAllowedCidrs, false)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
		}

		publicNetworking = &database.PostgreSQLPublicNetworking{
			AllowedCidrs: &publicAllowedCidrs,
			Enabled:      publicNetworkingModel.Enabled.ValueBoolPointer(),
			Hostname:     publicNetworkingModel.Hostname.ValueStringPointer(),
			IpAddress:    publicNetworkingModel.IPAddress.ValueStringPointer(),
		}
	}

	var scheduledBackups *database.PostgreSQLBackupSchedule
	if !applicationConfig.ScheduledBackups.IsUnknown() {
		var scheduledBackupsModel ScheduledBackupsModel
		resp.Diagnostics.Append(applicationConfig.ScheduledBackups.As(ctx, &scheduledBackupsModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		var schedule ScheduleModel
		resp.Diagnostics.Append(scheduledBackupsModel.Schedule.As(ctx, &schedule, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		scheduledBackups = &database.PostgreSQLBackupSchedule{
			Retention: scheduledBackupsModel.Retention.ValueInt64Pointer(),
			Schedule: &database.PostgreSQLBackupScheduleConfig{
				Hour:   schedule.Hour.ValueInt64Pointer(),
				Minute: schedule.Minute.ValueInt64Pointer(),
			},
		}
	}

	var serviceConfig ServiceConfigModel
	resp.Diagnostics.Append(plan.ServiceConfig.As(ctx, &serviceConfig, basetypes.ObjectAsOptions{})...)
	if resp.Diagnostics.HasError() {
		return
	}

	var maintenanceWindow *database.PostgreSQLMaintenance
	if !serviceConfig.MaintenanceWindow.IsUnknown() {
		var maintenanceWindowModel MaintenanceWindowModel
		resp.Diagnostics.Append(serviceConfig.MaintenanceWindow.As(ctx, &maintenanceWindowModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		maintenanceWindow = &database.PostgreSQLMaintenance{
			DayOfWeek:   maintenanceWindowModel.DayOfWeek.ValueInt64Pointer(),
			StartHour:   maintenanceWindowModel.StartHour.ValueInt64Pointer(),
			StartMinute: maintenanceWindowModel.StartMinute.ValueInt64Pointer(),
		}
	}

	var recovery *database.PostgreSQLRecovery
	if !applicationConfig.Recovery.IsUnknown() && !applicationConfig.Recovery.IsNull() {
		var recoveryModel RecoveryModel
		resp.Diagnostics.Append(applicationConfig.Recovery.As(ctx, &recoveryModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		recovery = &database.PostgreSQLRecovery{
			Exclusive:  recoveryModel.Exclusive.ValueBoolPointer(),
			Source:     recoveryModel.Source.ValueStringPointer(),
			TargetLsn:  recoveryModel.TargetLsn.ValueStringPointer(),
			TargetName: recoveryModel.TargetName.ValueStringPointer(),
			TargetTime: recoveryModel.TargetTime.ValueStringPointer(),
			TargetXid:  recoveryModel.TargetXid.ValueStringPointer(),
		}
	}

	var features *map[string]database.PostgreSQLApplicationConfigFeatures
	if !applicationConfig.Features.IsUnknown() && !applicationConfig.Features.IsNull() {
		resp.Diagnostics.Append(applicationConfig.Features.ElementsAs(ctx, &features, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var parameters *database.PostgreSQLParametersRequest
	if !applicationConfig.Parameters.IsUnknown() && !applicationConfig.Parameters.IsNull() {
		var postgreSQLParametersModel *PostgreSQLParametersModel
		resp.Diagnostics.Append(applicationConfig.Parameters.As(ctx, &postgreSQLParametersModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		parameters = &database.PostgreSQLParametersRequest{
			LogConnections:    optionalBoolToPostgresString(postgreSQLParametersModel.LogConnections.ValueBoolPointer()),
			LogDisconnections: optionalBoolToPostgresString(postgreSQLParametersModel.LogDisconnections.ValueBoolPointer()),
			MaxConnections:    optionalInt64ToString(postgreSQLParametersModel.MaxConnections.ValueInt64Pointer()),
		}
	}

	createRequest := database.PostgreSQLCreateRequest{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueStringPointer(),
		ServiceConfig: database.PostgreSQLServiceConfig{
			Disksize:          serviceConfig.Disksize.ValueInt64Pointer(),
			Type:              serviceConfig.ServiceConfigType.ValueString(),
			Flavor:            serviceConfig.Flavor.ValueString(),
			Region:            serviceConfig.Region.ValueString(),
			MaintenanceWindow: maintenanceWindow,
		},
		ApplicationConfig: database.PostgreSQLApplicationConfig{
			Type:              applicationConfig.ApplicationConfigType.ValueString(),
			Password:          applicationConfig.Password.ValueString(),
			Instances:         applicationConfig.Instances.ValueInt64Pointer(),
			Version:           applicationConfig.Version.ValueString(),
			ScheduledBackups:  scheduledBackups,
			PrivateNetworking: privateNetworking,
			PublicNetworking:  publicNetworking,
			Recovery:          recovery,
			Features:          features,
			Parameters:        parameters,
		},
	}

	d, _ := json.Marshal(createRequest)
	tflog.Debug(ctx, string(d), nil)

	// Create new db
	createResponse, err := r.client.CreatePostgreSQL(ctx, r.organization.ValueString(), r.project.ValueString(), createRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating database",
			"Could not create database, unexpected error: "+err.Error(),
		)
		return
	}

	var response database.PostgreSQLGetResponse
	if r.waitForCreation.ValueBool() {
		for {
			response, err = r.client.GetPostgreSQL(ctx, r.organization.ValueString(), r.project.ValueString(), createResponse.Uuid)
			if err != nil {
				resp.Diagnostics.AddError(
					"Error waiting for created database",
					"Could not create database, unexpected error: "+err.Error(),
				)
				return
			}
			if response.Status == database.StateReady && response.ResourceStatus == resourceSynced {
				break
			}
			select {
			case <-ctx.Done():
				return
			default:
				time.Sleep(30 * time.Second)
			}
		}
	}

	diags = psqlGetResponseToModel(ctx, response, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = removeUnsetNetworkingBlocks(ctx, req.Config, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

// Delete resource.
func (r *DatabaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Get current state
	var state DatabaseModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeletePostgreSQL(ctx, r.organization.ValueString(), r.project.ValueString(), state.Uuid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to delete Database",
			err.Error(),
		)
		return
	}
}

// Update resource.
func (r *DatabaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Get plan
	var plan DatabaseModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var applicationConfig ApplicationConfigModel
	diags = plan.ApplicationConfig.As(ctx, &applicationConfig, basetypes.ObjectAsOptions{})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var privateNetworking *database.PostgreSQLPrivateNetworking
	if !applicationConfig.PrivateNetworking.IsUnknown() && !applicationConfig.PrivateNetworking.IsNull() {
		var privateNetworkingModel PrivateNetworkingModel
		diags = applicationConfig.PrivateNetworking.As(ctx, &privateNetworkingModel, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		privateNetworking = &database.PostgreSQLPrivateNetworking{
			Enabled:          privateNetworkingModel.Enabled.ValueBoolPointer(),
			Hostname:         privateNetworkingModel.Hostname.ValueStringPointer(),
			IpAddress:        privateNetworkingModel.IPAddress.ValueStringPointer(),
			SharedNetworkId:  privateNetworkingModel.SharedNetworkID.ValueStringPointer(),
			SharedSubnetCidr: privateNetworkingModel.SharedSubnetCIDR.ValueStringPointer(),
			SharedSubnetId:   privateNetworkingModel.SharedSubnetID.ValueStringPointer(),
		}

		if !privateNetworkingModel.AllowedCIDRs.IsNull() && !privateNetworkingModel.AllowedCIDRs.IsUnknown() {
			var privateAllowedCidrs []string
			diags = privateNetworkingModel.AllowedCIDRs.ElementsAs(ctx, &privateAllowedCidrs, false)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			if len(privateAllowedCidrs) > 0 {
				privateNetworking.AllowedCidrs = &privateAllowedCidrs
			}
		}

	}

	var publicNetworking *database.PostgreSQLPublicNetworking
	if !applicationConfig.PublicNetworking.IsUnknown() && !applicationConfig.PublicNetworking.IsNull() {
		var publicNetworkingModel PublicNetworkingModel
		diags = applicationConfig.PublicNetworking.As(ctx, &publicNetworkingModel, basetypes.ObjectAsOptions{})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		publicNetworking = &database.PostgreSQLPublicNetworking{
			Enabled:   publicNetworkingModel.Enabled.ValueBoolPointer(),
			Hostname:  publicNetworkingModel.Hostname.ValueStringPointer(),
			IpAddress: publicNetworkingModel.IPAddress.ValueStringPointer(),
		}

		if !publicNetworkingModel.AllowedCIDRs.IsNull() && !publicNetworkingModel.AllowedCIDRs.IsUnknown() {
			var publicAllowedCidrs []string
			diags = publicNetworkingModel.AllowedCIDRs.ElementsAs(ctx, &publicAllowedCidrs, false)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			if len(publicAllowedCidrs) > 0 {
				publicNetworking.AllowedCidrs = &publicAllowedCidrs
			}
		}
	}

	var scheduledBackups *database.PostgreSQLBackupSchedule
	if !applicationConfig.ScheduledBackups.IsUnknown() {
		var scheduledBackupsModel ScheduledBackupsModel
		resp.Diagnostics.Append(applicationConfig.ScheduledBackups.As(ctx, &scheduledBackupsModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		var schedule ScheduleModel
		resp.Diagnostics.Append(scheduledBackupsModel.Schedule.As(ctx, &schedule, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		scheduledBackups = &database.PostgreSQLBackupSchedule{
			Retention: scheduledBackupsModel.Retention.ValueInt64Pointer(),
			Schedule: &database.PostgreSQLBackupScheduleConfig{
				Hour:   schedule.Hour.ValueInt64Pointer(),
				Minute: schedule.Minute.ValueInt64Pointer(),
			},
		}
	}

	var recovery *database.PostgreSQLRecovery
	if !applicationConfig.Recovery.IsUnknown() && !applicationConfig.Recovery.IsNull() {
		var recoveryModel RecoveryModel
		resp.Diagnostics.Append(applicationConfig.Recovery.As(ctx, &recoveryModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		recovery = &database.PostgreSQLRecovery{
			Exclusive:  recoveryModel.Exclusive.ValueBoolPointer(),
			Source:     recoveryModel.Source.ValueStringPointer(),
			TargetLsn:  recoveryModel.TargetLsn.ValueStringPointer(),
			TargetName: recoveryModel.TargetName.ValueStringPointer(),
			TargetTime: recoveryModel.TargetTime.ValueStringPointer(),
			TargetXid:  recoveryModel.TargetXid.ValueStringPointer(),
		}
	}

	var serviceConfig ServiceConfigModel
	resp.Diagnostics.Append(plan.ServiceConfig.As(ctx, &serviceConfig, basetypes.ObjectAsOptions{})...)
	if resp.Diagnostics.HasError() {
		return
	}

	var maintenanceWindow *database.PostgreSQLMaintenance
	if !serviceConfig.MaintenanceWindow.IsUnknown() {
		var maintenanceWindowModel MaintenanceWindowModel
		resp.Diagnostics.Append(serviceConfig.MaintenanceWindow.As(ctx, &maintenanceWindowModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		maintenanceWindow = &database.PostgreSQLMaintenance{
			DayOfWeek:   maintenanceWindowModel.DayOfWeek.ValueInt64Pointer(),
			StartHour:   maintenanceWindowModel.StartHour.ValueInt64Pointer(),
			StartMinute: maintenanceWindowModel.StartMinute.ValueInt64Pointer(),
		}
	}

	var features *map[string]database.PostgreSQLApplicationConfigFeatures
	if !applicationConfig.Features.IsUnknown() && !applicationConfig.Features.IsNull() {
		resp.Diagnostics.Append(applicationConfig.Features.ElementsAs(ctx, &features, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var parameters *database.PostgreSQLParametersRequest
	if !applicationConfig.Parameters.IsUnknown() && !applicationConfig.Parameters.IsNull() {
		var postgreSQLParametersModel *PostgreSQLParametersModel
		resp.Diagnostics.Append(applicationConfig.Parameters.As(ctx, &postgreSQLParametersModel, basetypes.ObjectAsOptions{})...)
		if resp.Diagnostics.HasError() {
			return
		}

		parameters = &database.PostgreSQLParametersRequest{
			LogConnections:    optionalBoolToPostgresString(postgreSQLParametersModel.LogConnections.ValueBoolPointer()),
			LogDisconnections: optionalBoolToPostgresString(postgreSQLParametersModel.LogDisconnections.ValueBoolPointer()),
			MaxConnections:    optionalInt64ToString(postgreSQLParametersModel.MaxConnections.ValueInt64Pointer()),
		}
	}

	updateRequest := database.PostgreSQLCreateRequest{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueStringPointer(),
		ServiceConfig: database.PostgreSQLServiceConfig{
			Disksize:          serviceConfig.Disksize.ValueInt64Pointer(),
			Type:              serviceConfig.ServiceConfigType.ValueString(),
			Flavor:            serviceConfig.Flavor.ValueString(),
			Region:            serviceConfig.Region.ValueString(),
			MaintenanceWindow: maintenanceWindow,
		},
		ApplicationConfig: database.PostgreSQLApplicationConfig{
			Type:              applicationConfig.ApplicationConfigType.ValueString(),
			Password:          applicationConfig.Password.ValueString(),
			Instances:         applicationConfig.Instances.ValueInt64Pointer(),
			Version:           applicationConfig.Version.ValueString(),
			ScheduledBackups:  scheduledBackups,
			PrivateNetworking: privateNetworking,
			PublicNetworking:  publicNetworking,
			Recovery:          recovery,
			Features:          features,
			Parameters:        parameters,
		},
	}

	d, _ := json.Marshal(updateRequest)
	tflog.Debug(ctx, string(d), nil)

	// Update psql
	_, err := r.client.UpdatePostgreSQL(ctx, r.organization.ValueString(), r.project.ValueString(), plan.Uuid.ValueString(), updateRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating database",
			"Could not update database, unexpected error: "+err.Error(),
		)
		resp.Diagnostics.Append(diags...)
		return
	}

	var response database.PostgreSQLGetResponse
	for {
		response, err = r.client.GetPostgreSQL(ctx, r.organization.ValueString(), r.project.ValueString(), plan.Uuid.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error waiting for update",
				"Could not apply requested changes to database, unexpected error: "+err.Error(),
			)
			return
		}
		if response.Status == database.StateReady && response.ResourceStatus == resourceSynced {
			break
		}
		select {
		case <-ctx.Done():
			return
		default:
			time.Sleep(30 * time.Second)
		}
	}

	diags = psqlGetResponseToModel(ctx, response, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = removeUnsetNetworkingBlocks(ctx, req.Config, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *DatabaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("uuid"), req, resp)
}

// Schema defines the schema for the resource.
func (r *DatabaseResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemaV0(ctx)
}

func (r *DatabaseResource) MoveState(ctx context.Context) []resource.StateMover {
	return []resource.StateMover{}
}

func schemaV0(ctx context.Context) schema.Schema {
	return schema.Schema{
		Version: 0,
		Attributes: map[string]schema.Attribute{
			"application_config": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"instances": schema.Int64Attribute{
						Required:    true,
						Description: "Node count of the database cluster.",
						Validators: []validator.Int64{
							int64validator.AtMost(5),
						},
					},
					"password": schema.StringAttribute{
						Required:    true,
						Sensitive:   true,
						Description: "Password for the admin user.",
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(16),
						},
					},
					"recovery": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"exclusive": schema.BoolAttribute{
								Optional:    true,
								Description: "Set to true, when the given target should be excluded.",
							},
							"source": schema.StringAttribute{
								Required:    true,
								Description: "UUID of the source database.",
							},
							"target_lsn": schema.StringAttribute{
								Optional:    true,
								Description: "LSN of the write-ahead log location up to which recovery will proceed. target_* parameters are mutually exclusive.",
							},
							"target_name": schema.StringAttribute{
								Optional:    true,
								Description: "Named restore point (created with pg_create_restore_point()) to which recovery will proceed. target_* parameters are mutually exclusive.",
							},
							"target_time": schema.StringAttribute{
								Optional:    true,
								Description: "Time stamp up to which recovery will proceed, expressed in RFC 3339 format. target_* parameters are mutually exclusive.",
							},
							"target_xid": schema.StringAttribute{
								Optional:    true,
								Description: "Transaction ID up to which recovery will proceed. target_* parameters are mutually exclusive.",
							},
						},
						Optional: true,
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.UseStateForUnknown(),
							objectplanmodifier.RequiresReplaceIfConfigured(),
						},
					},
					"scheduled_backups": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"retention": schema.Int64Attribute{
								Optional:    true,
								Computed:    true,
								Description: "Duration in days for which backups should be stored.",
								Validators: []validator.Int64{
									int64validator.Between(7, 90),
								},
								Default: int64default.StaticInt64(7),
							},
							"schedule": schema.SingleNestedAttribute{
								Attributes: map[string]schema.Attribute{
									"hour": schema.Int64Attribute{
										Optional:    true,
										Computed:    true,
										Description: "Hour when the full backup should start. If this value is omitted, a random hour between 1am and 5am will be generated.",
										Validators: []validator.Int64{
											int64validator.Between(0, 23),
										},
										PlanModifiers: []planmodifier.Int64{
											int64planmodifier.UseNonNullStateForUnknown(),
										},
									},
									"minute": schema.Int64Attribute{
										Optional:    true,
										Computed:    true,
										Description: "Minute when the full backup should start. If this value is omitted, a random minute will be generated.",
										Validators: []validator.Int64{
											int64validator.Between(0, 59),
										},
										PlanModifiers: []planmodifier.Int64{
											int64planmodifier.UseNonNullStateForUnknown(),
										},
									},
								},
								Optional:    true,
								Computed:    true,
								Description: "Schedules for the backup policy.",
								PlanModifiers: []planmodifier.Object{
									objectplanmodifier.UseNonNullStateForUnknown(),
								},
							},
						},
						Optional:    true,
						Computed:    true,
						Description: "Scheduled backups policy for the database.",
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.UseNonNullStateForUnknown(),
						},
					},
					"type": schema.StringAttribute{
						Required:    true,
						Description: "Type of the database. Currently only supports 'postgresql'.",
					},
					"version": schema.StringAttribute{
						Required:    true,
						Description: "Minor version of PostgreSQL.",
					},
					"features": schema.MapAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Description: "Feature for PostgreSQL database.",
						Validators: []validator.Map{
							mapvalidator.ValueStringsAre(stringvalidator.OneOf("on", "off")),
						},
					},
					"parameters": schema.SingleNestedAttribute{
						Optional: true,
						Computed: true,
						Attributes: map[string]schema.Attribute{
							"log_connections": schema.BoolAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Bool{
									boolplanmodifier.UseNonNullStateForUnknown(),
								},
							},
							"log_disconnections": schema.BoolAttribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Bool{
									boolplanmodifier.UseNonNullStateForUnknown(),
								},
							},
							"max_connections": schema.Int64Attribute{
								Optional: true,
								Computed: true,
								PlanModifiers: []planmodifier.Int64{
									int64planmodifier.UseNonNullStateForUnknown(),
								},
							},
						},
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.UseNonNullStateForUnknown(),
						},
					},
					"private_networking": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Optional:    true,
								Computed:    true,
								Description: "Set to true, when private networking should be enabled.",
							},
							"allowed_cidrs": schema.ListAttribute{
								ElementType: types.StringType,
								Optional:    true,
								Description: "List of IP addresses, that should be allowed to connect to the database via private networking.",
							},
							"hostname": schema.StringAttribute{
								//Read only
								Computed:    true,
								Description: "DNS name of the database in the format uuid.postgresql-private.syseleven.services.",
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseNonNullStateForUnknown(),
								},
							},
							"ip_address": schema.StringAttribute{
								//Read only
								Computed:    true,
								Description: "Private IP address of the database. It will be 'pending' if no address has been assigned yet.",
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseNonNullStateForUnknown(),
								},
							},
							"shared_subnet_cidr": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: "The subnet cidr for the shared network. Make sure this does not collide with other subnets you already use in your project.",
								// default exists because we set this value in the API if no value is given.
								// if we don't set this default and no value is given by the user the provider would run into an error because it did not expect this attribute to be set after creation
								// we can't use regular default value because we need conditional defaults otherwise the provider produces inconsistent results when private networking is disabled
								PlanModifiers: []planmodifier.String{
									&defaultPrivateSubnetCidrModyfier{},
								},
							},
							"shared_subnet_id": schema.StringAttribute{
								//Read only
								Computed:    true,
								Description: "Openstack ID of the shared subnet.",
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseNonNullStateForUnknown(),
								},
							},
							"shared_network_id": schema.StringAttribute{
								//Read only
								Computed:    true,
								Description: "Openstack ID of the shared network.",
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseNonNullStateForUnknown(),
								},
							},
						},
						Optional: true,
					},
					"public_networking": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"enabled": schema.BoolAttribute{
								Optional:    true,
								Computed:    true,
								Description: "Set to true, when public networking should be enabled.",
							},
							"allowed_cidrs": schema.ListAttribute{
								ElementType: types.StringType,
								Optional:    true,
								Description: "List of IP addresses, that should be allowed to connect to the database via public networking.",
							},
							"hostname": schema.StringAttribute{
								//Read only
								Computed:    true,
								Description: "DNS name of the database in the format uuid.postgresql.syseleven.services.",
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseNonNullStateForUnknown(),
								},
							},
							"ip_address": schema.StringAttribute{
								//Read only
								Computed:    true,
								Description: "Public IP address of the database. It will be 'pending' if no address has been assigned yet.",
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseNonNullStateForUnknown(),
								},
							},
						},
						Optional:   true,
						Validators: []validator.Object{},
					},
				},
				Required: true,
			},
			"created_at": schema.StringAttribute{
				//Read only
				CustomType:  timetypes.RFC3339Type{},
				Computed:    true,
				Description: "Date when the database was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"created_by": schema.StringAttribute{
				//Read only
				Computed:    true,
				Description: "Initial creator of the database.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Fulltext description of the database.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(0, 128),
				},
				Default: stringdefault.StaticString(""),
			},
			"last_modified_at": schema.StringAttribute{
				//Read only
				CustomType:  timetypes.RFC3339Type{},
				Computed:    true,
				Description: "Date when the database was last modified.",
			},
			"last_modified_by": schema.StringAttribute{
				//Read only
				Computed:    true,
				Description: "User who last changed the database.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the database.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					stringvalidator.RegexMatches(regexp.MustCompile("^(([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9])?$"), ""),
				},
			},
			"service_config": schema.SingleNestedAttribute{
				Attributes: map[string]schema.Attribute{
					"disksize": schema.Int64Attribute{
						Required:    true,
						Description: "Disksize in GB.",
						Validators: []validator.Int64{
							int64validator.Between(5, 500),
						},
					},
					"flavor": schema.StringAttribute{
						Required:    true,
						Description: "VM flavor to use.",
					},
					"maintenance_window": schema.SingleNestedAttribute{
						Attributes: map[string]schema.Attribute{
							"day_of_week": schema.Int64Attribute{
								Optional:    true,
								Computed:    true,
								Description: "Day of week as a cron time (0=Sun, 1=Mon, ..., 6=Sat). If omitted, a random day will be used.",
								PlanModifiers: []planmodifier.Int64{
									int64planmodifier.UseNonNullStateForUnknown(),
								},
							},
							"start_hour": schema.Int64Attribute{
								Optional:    true,
								Computed:    true,
								Description: "Hour when the maintenance window starts. If omitted, a random hour between 20 and 4 will be used.",
								PlanModifiers: []planmodifier.Int64{
									int64planmodifier.UseNonNullStateForUnknown(),
								},
							},
							"start_minute": schema.Int64Attribute{
								Optional:    true,
								Computed:    true,
								Description: "Minute when the maintenance window starts. If omitted, a random minute will be used.",
								PlanModifiers: []planmodifier.Int64{
									int64planmodifier.UseNonNullStateForUnknown(),
								},
							},
						},
						Optional:    true,
						Computed:    true,
						Description: "Maintenance window in UTC. This will be a time window for updates and maintenance. If omitted, a random window will be generated.",
						PlanModifiers: []planmodifier.Object{
							objectplanmodifier.UseNonNullStateForUnknown(),
						},
					},
					"region": schema.StringAttribute{
						Optional: true,
						// Computed because we potentially set this automatically for the user based on the provider config
						Computed:    true,
						Description: "Region for the database. If omitted the provider region will be used instead.",
						Validators: []validator.String{
							stringvalidator.OneOf("ham1", "dus2"),
						},
					},
					"type": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Type of the service you want to create (default `database`)",
						Default:     stringdefault.StaticString("database"),
					},
				},
				Required: true,
			},
			"status": schema.StringAttribute{
				//Read only
				Computed:    true,
				Description: "Overall status of the database.",
			},
			"phase": schema.StringAttribute{
				//Read only
				Computed:    true,
				Description: "Detailed status of the database.",
			},
			"resource_status": schema.StringAttribute{
				//Read only
				Computed:    true,
				Description: "Sync status of the database.",
			},
			"uuid": schema.StringAttribute{
				//Read only
				Computed:    true,
				Description: "UUID of the database.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
		},
	}
}

// neccessary helper because our API always returns private/public networkig blocks
// but Terraform really really can't handle it well when blocks are absent/null
// in the configuration, but set in the state. It leads to all kinds of issues
// and no workaround works well enough and introduces other issues/bugs
// so the "cleanest" solution is to ignore networking blocks from the API if no
// configuration for that networking type is set
func removeUnsetNetworkingBlocks(ctx context.Context, cfg tfsdk.Config, plannedState *DatabaseModel) diag.Diagnostics {
	var diags diag.Diagnostics

	// should never be null or unknown, but it's not our job to fail if it is here, just skip
	if plannedState.ApplicationConfig.IsNull() || plannedState.ApplicationConfig.IsUnknown() {
		return nil
	}

	plannedApplicationConfig := ApplicationConfigModel{}
	configuredApplicationConfig := ApplicationConfigModel{}

	diags = plannedState.ApplicationConfig.As(ctx, &plannedApplicationConfig, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return diags
	}

	diags = cfg.GetAttribute(ctx, path.Root("application_config"), &configuredApplicationConfig)
	if diags.HasError() {
		return diags
	}

	privateNetworkingConfig := configuredApplicationConfig.PrivateNetworking
	publicNetworkingConfig := configuredApplicationConfig.PublicNetworking

	if privateNetworkingConfig.IsNull() || privateNetworkingConfig.IsUnknown() {
		plannedApplicationConfig.PrivateNetworking = types.ObjectNull(PrivateNetworkingModel{}.AttributeTypes())
	}
	if publicNetworkingConfig.IsNull() || publicNetworkingConfig.IsUnknown() {
		plannedApplicationConfig.PublicNetworking = types.ObjectNull(PublicNetworkingModel{}.AttributeTypes())
	}

	plannedState.ApplicationConfig, diags = types.ObjectValueFrom(ctx, plannedApplicationConfig.AttributeTypes(), plannedApplicationConfig)
	return diags
}

// since we don't have local config as context during read operation
// we identify based on previous state if we need to strip networking config
func removeUnsetNetworkingBlocksDuringRead(ctx context.Context, previousState tfsdk.State, readResponse *DatabaseModel) diag.Diagnostics {
	var diags diag.Diagnostics

	// should never be null or unknown, but it's not our job to fail if it is here, just skip
	if readResponse.ApplicationConfig.IsNull() || readResponse.ApplicationConfig.IsUnknown() {
		return nil
	}

	previousStateModel := DatabaseModel{}
	diags = previousState.Get(ctx, &previousStateModel)
	if diags.HasError() {
		return diags
	}

	readResponseApplicationConfig := ApplicationConfigModel{}
	diags = readResponse.ApplicationConfig.As(ctx, &readResponseApplicationConfig, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return diags
	}

	previousStateApplicationConfig := ApplicationConfigModel{}
	if previousStateModel.ApplicationConfig.IsNull() || previousStateModel.ApplicationConfig.IsUnknown() {
		// if previousState is Null or Unknown we strip public/private networking config if it is disabled
		// this assumes the practicioner has not set the config explicitly to disabled
		// if the practitioner imports a database with explicitly disabled network config this breaks
		if !readResponseApplicationConfig.PrivateNetworking.IsUnknown() && !readResponseApplicationConfig.PrivateNetworking.IsNull() {
			readReponsePrivateNetworkingConfig := PrivateNetworkingModel{}
			diags = readResponseApplicationConfig.PrivateNetworking.As(ctx, &readReponsePrivateNetworkingConfig, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return diags
			}
			if !readReponsePrivateNetworkingConfig.Enabled.ValueBool() {
				readResponseApplicationConfig.PrivateNetworking = types.ObjectNull(PrivateNetworkingModel{}.AttributeTypes())
			}
		}
		if !readResponseApplicationConfig.PublicNetworking.IsUnknown() && !readResponseApplicationConfig.PublicNetworking.IsNull() {
			readReponsePublicNetworkingConfig := PublicNetworkingModel{}
			diags = readResponseApplicationConfig.PublicNetworking.As(ctx, &readReponsePublicNetworkingConfig, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return diags
			}
			if !readReponsePublicNetworkingConfig.Enabled.ValueBool() {
				readResponseApplicationConfig.PublicNetworking = types.ObjectNull(PublicNetworkingModel{}.AttributeTypes())
			}
		}
	} else {
		// if previousState exists we can strip private/public networking config based on if it was stripped before
		diags = previousStateModel.ApplicationConfig.As(ctx, &previousStateApplicationConfig, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true})
		if diags.HasError() {
			return diags
		}
		privateNetworkingConfig := previousStateApplicationConfig.PrivateNetworking
		publicNetworkingConfig := previousStateApplicationConfig.PublicNetworking
		if privateNetworkingConfig.IsNull() || privateNetworkingConfig.IsUnknown() {
			readResponseApplicationConfig.PrivateNetworking = types.ObjectNull(PrivateNetworkingModel{}.AttributeTypes())
		}
		if publicNetworkingConfig.IsNull() || publicNetworkingConfig.IsUnknown() {
			readResponseApplicationConfig.PublicNetworking = types.ObjectNull(PublicNetworkingModel{}.AttributeTypes())
		}
	}

	readResponse.ApplicationConfig, diags = types.ObjectValueFrom(ctx, readResponseApplicationConfig.AttributeTypes(), readResponseApplicationConfig)
	return diags
}

func psqlGetResponseToModel(ctx context.Context, db database.PostgreSQLGetResponse, model *DatabaseModel) diag.Diagnostics {
	var diags diag.Diagnostics

	serviceConfig := ServiceConfigModel{
		Disksize:          types.Int64PointerValue(db.ServiceConfig.Disksize),
		ServiceConfigType: types.StringValue(db.ServiceConfig.Type),
		Flavor:            types.StringValue(db.ServiceConfig.Flavor),
		Region:            types.StringValue(db.ServiceConfig.Region),
	}

	if db.ServiceConfig.MaintenanceWindow != nil {
		maintenanceWindow := MaintenanceWindowModel{
			DayOfWeek:   types.Int64PointerValue(db.ServiceConfig.MaintenanceWindow.DayOfWeek),
			StartHour:   types.Int64PointerValue(db.ServiceConfig.MaintenanceWindow.StartHour),
			StartMinute: types.Int64PointerValue(db.ServiceConfig.MaintenanceWindow.StartMinute),
		}
		objectValue, conversionDiags := types.ObjectValueFrom(ctx, maintenanceWindow.AttributeTypes(), maintenanceWindow)
		diags.Append(conversionDiags...)
		serviceConfig.MaintenanceWindow = objectValue
	}

	applicationConfig := ApplicationConfigModel{}
	if !model.ApplicationConfig.IsNull() && !model.ApplicationConfig.IsUnknown() {
		diags.Append(model.ApplicationConfig.As(ctx, &applicationConfig, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return diags
		}
	} else {
		applicationConfig.Features = types.MapNull(types.StringType)
		applicationConfig.Instances = types.Int64PointerValue(db.ApplicationConfig.Instances)
		applicationConfig.ApplicationConfigType = types.StringValue(db.ApplicationConfig.Type)
		applicationConfig.Version = types.StringValue(db.ApplicationConfig.Version)
	}

	if db.ApplicationConfig.ScheduledBackups != nil && db.ApplicationConfig.ScheduledBackups.Schedule != nil {
		scheduledBackups := ScheduledBackupsModel{
			Retention: types.Int64PointerValue(db.ApplicationConfig.ScheduledBackups.Retention),
		}

		schedule := ScheduleModel{
			Hour:   types.Int64PointerValue(db.ApplicationConfig.ScheduledBackups.Schedule.Hour),
			Minute: types.Int64PointerValue(db.ApplicationConfig.ScheduledBackups.Schedule.Minute),
		}
		objectValue, conversionDiags := types.ObjectValueFrom(ctx, schedule.AttributeTypes(), schedule)
		diags.Append(conversionDiags...)
		scheduledBackups.Schedule = objectValue

		objectValue, conversionDiags = types.ObjectValueFrom(ctx, scheduledBackups.AttributeTypes(), scheduledBackups)
		diags.Append(conversionDiags...)
		applicationConfig.ScheduledBackups = objectValue
	} else {
		applicationConfig.ScheduledBackups = types.ObjectNull(ScheduleModel{}.AttributeTypes())
	}

	// Make sure we set the recovery block to the correct null object for all cases that don't specify any recovery
	// otherwise we produce inconsistent results because our API does not ever return recovery information
	// we have to keep recovery as a technical possible value in state so resources that do specify it can see it in their plan and react to changes
	if db.ApplicationConfig.Recovery == nil && (applicationConfig.Recovery.IsNull() || applicationConfig.Recovery.IsUnknown()) {
		applicationConfig.Recovery = types.ObjectNull(RecoveryModel{}.AttributeTypes())
	}

	if db.ApplicationConfig.PrivateNetworking != nil {
		tflog.Debug(ctx, "got private networking")
		var privateAllowedCidrs types.List
		if db.ApplicationConfig.PrivateNetworking.AllowedCidrs != nil {
			var d diag.Diagnostics
			privateAllowedCidrs, d = types.ListValueFrom(ctx, types.StringType, db.ApplicationConfig.PrivateNetworking.AllowedCidrs)
			diags.Append(d...)
		} else {
			privateAllowedCidrs = types.ListNull(types.StringType)
		}

		var sharedSubnetCIDRRead types.String
		if db.ApplicationConfig.PrivateNetworking.SharedSubnetCidr != nil {
			sharedSubnetCIDRRead = types.StringPointerValue(db.ApplicationConfig.PrivateNetworking.SharedSubnetCidr)
		} else {
			sharedSubnetCIDRRead = types.StringNull()
		}

		privateNetworking := PrivateNetworkingModel{
			Enabled:          types.BoolPointerValue(db.ApplicationConfig.PrivateNetworking.Enabled),
			Hostname:         types.StringPointerValue(db.ApplicationConfig.PrivateNetworking.Hostname),
			IPAddress:        types.StringPointerValue(db.ApplicationConfig.PrivateNetworking.IpAddress),
			AllowedCIDRs:     privateAllowedCidrs,
			SharedSubnetCIDR: sharedSubnetCIDRRead,
			SharedSubnetID:   types.StringPointerValue(db.ApplicationConfig.PrivateNetworking.SharedSubnetId),
			SharedNetworkID:  types.StringPointerValue(db.ApplicationConfig.PrivateNetworking.SharedNetworkId),
		}
		objectValue, conversionDiags := types.ObjectValueFrom(ctx, privateNetworking.AttributeTypes(), privateNetworking)
		diags.Append(conversionDiags...)
		applicationConfig.PrivateNetworking = objectValue
	} else {
		applicationConfig.PrivateNetworking = types.ObjectNull(PrivateNetworkingModel{}.AttributeTypes())
	}

	if db.ApplicationConfig.PublicNetworking != nil {
		var publicAllowedCidrs types.List
		if db.ApplicationConfig.PublicNetworking.AllowedCidrs != nil {
			var d diag.Diagnostics
			publicAllowedCidrs, d = types.ListValueFrom(ctx, types.StringType, db.ApplicationConfig.PublicNetworking.AllowedCidrs)
			diags.Append(d...)
		} else {
			publicAllowedCidrs = types.ListNull(types.StringType)
		}

		publicNetworking := PublicNetworkingModel{
			Enabled:      types.BoolPointerValue(db.ApplicationConfig.PublicNetworking.Enabled),
			Hostname:     types.StringPointerValue(db.ApplicationConfig.PublicNetworking.Hostname),
			IPAddress:    types.StringPointerValue(db.ApplicationConfig.PublicNetworking.IpAddress),
			AllowedCIDRs: publicAllowedCidrs,
		}
		objectValue, conversionDiags := types.ObjectValueFrom(ctx, publicNetworking.AttributeTypes(), publicNetworking)
		diags.Append(conversionDiags...)
		applicationConfig.PublicNetworking = objectValue

	} else {
		applicationConfig.PublicNetworking = types.ObjectNull(PublicNetworkingModel{}.AttributeTypes())
	}

	if db.ApplicationConfig.Features != nil {
		var conversionDiags []diag.Diagnostic
		applicationConfig.Features, conversionDiags = types.MapValueFrom(ctx, types.StringType, *db.ApplicationConfig.Features)
		diags.Append(conversionDiags...)
	}

	if db.ApplicationConfig.Parameters != nil {
		postgreSQLParameters := PostgreSQLParametersModel{
			LogConnections:    types.BoolPointerValue(postgresStringToOptionalBool(db.ApplicationConfig.Parameters.LogConnections)),
			LogDisconnections: types.BoolPointerValue(postgresStringToOptionalBool(db.ApplicationConfig.Parameters.LogDisconnections)),
			MaxConnections:    types.Int64PointerValue(postgresStringToOptionalInt64(db.ApplicationConfig.Parameters.MaxConnections)),
		}
		objectValue, conversionDiags := types.ObjectValueFrom(ctx, postgreSQLParameters.AttributeTypes(), postgreSQLParameters)
		diags.Append(conversionDiags...)
		applicationConfig.Parameters = objectValue
	}

	// Set refreshed Read only Attributes to State
	model.Uuid = types.StringValue(db.Uuid)
	model.Name = types.StringValue(db.Name)
	model.Description = types.StringPointerValue(db.Description)
	model.Status = types.StringValue(db.Status)
	model.Phase = types.StringValue(db.Phase)
	model.ResourceStatus = types.StringValue(db.ResourceStatus)
	model.CreatedBy = types.StringValue(db.CreatedBy)
	model.CreatedAt = timetypes.NewRFC3339TimePointerValue(db.CreatedAt)
	model.LastModifiedBy = types.StringValue(db.LastModifiedBy)
	model.LastModifiedAt = timetypes.NewRFC3339TimePointerValue(db.LastModifiedAt)

	var applicationConfigDiags diag.Diagnostics
	model.ApplicationConfig, applicationConfigDiags = types.ObjectValueFrom(ctx, applicationConfig.AttributeTypes(), applicationConfig)
	diags.Append(applicationConfigDiags...)

	var serviceConfigDiags diag.Diagnostics
	model.ServiceConfig, serviceConfigDiags = types.ObjectValueFrom(ctx, serviceConfig.AttributeTypes(), serviceConfig)
	diags.Append(serviceConfigDiags...)
	if diags.HasError() {
		return diags
	}

	ctx = tflog.SetField(ctx, "conversion_read_model", model)
	tflog.Debug(ctx, "Converted api read response to model")

	return diags
}

type defaultPrivateSubnetCidrModyfier struct{}

func (m *defaultPrivateSubnetCidrModyfier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	var defaultPrivateSubnetCidr string = "10.240.0.0/24"

	// do nothing during destroy operation
	if req.Plan.Raw.IsNull() {
		return
	}

	// only set consider default when configValue == null, everything else -> early return
	if !req.ConfigValue.IsNull() {
		// we have to set this explicitly to the config value otherwise the default unknown value would continiously trigger updates
		resp.PlanValue = req.ConfigValue
		return
	}

	var applicationConfigData ApplicationConfigModel
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("application_config"), &applicationConfigData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// do nothing if no private networking is configured
	if applicationConfigData.PrivateNetworking.IsNull() {
		// we have to set this explicitly to the config value otherwise the default unknown value would continiously trigger updates
		resp.PlanValue = req.ConfigValue
		return
	}

	// do nothing if no private networking is unknown
	if applicationConfigData.PrivateNetworking.IsUnknown() {
		return
	}

	var privateNetworkingData PrivateNetworkingModel
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("application_config").AtName("private_networking"), &privateNetworkingData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// do nothing if enabled is unknown
	if privateNetworkingData.Enabled.IsUnknown() {
		return
	}

	// do nothing if private Networking isn't enabled
	if !privateNetworkingData.Enabled.ValueBool() {
		// we have to set this explicitly to the config value otherwise the default unknown value would continiously trigger updates
		resp.PlanValue = req.ConfigValue
		return
	}

	// Set default if shared subnet CIDR isn't set
	if privateNetworkingData.SharedSubnetCIDR.IsUnknown() {
		resp.PlanValue = types.StringValue(defaultPrivateSubnetCidr)
	}
}

func (m *defaultPrivateSubnetCidrModyfier) Description(context.Context) string {
	return "Sets default shared subnet CIDR when private networking is enabled and no value is defined."
}

func (m *defaultPrivateSubnetCidrModyfier) MarkdownDescription(context.Context) string {
	return "Sets default shared subnet CIDR when private networking is enabled and no value is defined."
}

func optionalBoolToPostgresString(value *bool) *string {
	if value == nil {
		return nil
	}

	if *value {
		return new("on")
	}

	return new("off")
}

func postgresStringToOptionalBool(value *string) *bool {
	if value == nil {
		return nil
	}

	if *value == "on" {
		return new(true)
	}
	return new(false)
}

func optionalInt64ToString(value *int64) *string {
	if value == nil {
		return nil
	}

	return new(strconv.FormatInt(*value, 10))
}

func postgresStringToOptionalInt64(value *string) *int64 {
	if value == nil {
		return nil
	}

	val, err := strconv.ParseInt(*value, 10, 64)
	if err != nil {
		return nil
	}
	return &val
}
