package pg

import "strings"

const (
	SYS_SETTINGS_SQL = `select s.ck_id, s.cv_value, s.cv_description from t_sys_setting s where &FILTER`
	//	union all
	//select 'cache_date' as ck_id, TO_CHAR(now(),'YYYY-MM-DD"T"HH24:MI') as cv_value, 'Дата кэширования' as cv_description

	PAGE_SQL = `with recursive temp_tree_page as ( 
	select 
			p.ck_id, 
			p.ck_parent, 
			p.cv_url as cv_app_url, 
			p.cv_name as root, 
			jsonb_build_array(jsonb_build_object('cv_name', p.cv_name, 'ck_id', p.ck_id)) as cct_tree_path 
		from 
			t_page p 
		where p.ck_parent is null and p.cr_type = 3 
	union all 
		select 
			p.ck_id, 
			p.ck_parent, 
			op.cv_app_url, 
			op.root, 
			op.cct_tree_path || jsonb_build_array(jsonb_build_object('cv_name', p.cv_name, 'ck_id', p.ck_id)) as cct_tree_path 
		from 
			temp_tree_page op 
		join t_page p on 
			op.ck_id = p.ck_parent 
) 
select 
	p.ck_id as ck_page, 
	pav.cn_action as cn_action, 
	p.cv_url, 
	p.cv_name,
	jsonb_build_object(
	'children', coalesce(nullif(( 
		select 
			jsonb_agg(t.json ORDER BY t.cn_order) as children 
		from 
			( 
				select 
					pp.ck_id, 
					po.cn_order, 
					pkg_json.f_get_object(po.ck_id)::jsonb as json 
				from 
					t_page pp 
				join t_page_object po on 
					pp.ck_id = po.ck_page 
				where po.ck_parent is null and po.ck_id is not null and pp.ck_id = p.ck_id  
			) as t 
	)::text, '[null]'), '[]')::jsonb, 
	'global_value', coalesce(( 
		select 
			jsonb_object_agg(pv.cv_name, pv.cv_value) 
		from 
			t_page_variable pv 
		where 
			pv.ck_page = p.ck_id 
	)::text, '{}')::jsonb, 
	'route', (jsonb_build_object( 
	'ck_id', p.ck_id, 
	'ck_parent', p.ck_parent, 
	'cv_name', p.cv_name, 
	'cn_order', p.cn_order, 
	'cl_menu', p.cl_menu, 
	'cl_static', p.cl_static, 
	'cv_url', p.cv_url, 
	'ck_icon', p.ck_icon, 
	'ck_view', p.ck_view, 
	'cv_redirect_url', p.cv_redirect_url, 
	'cl_multi', p.cl_multi, 
	'cn_action_view', pav.cn_action, 
	'cn_action_edit', pae.cn_action, 
	'cv_icon_name', i.cv_name, 
	'cv_icon_font', i.cv_font, 
	'cv_app_url', ttp.cv_app_url, 
	'root', ttp.root, 
	'cct_tree_path', ttp.cct_tree_path, 
	'leaf', 'true' 
	) || coalesce((select 
		jsonb_object_agg(tpa.ck_attr, pkg_json.f_decode_attr(tpa.cv_value, coalesce(da.ck_parent, a2.ck_d_data_type), tpa.ck_attr)) 
		from 
			t_page_attr tpa 
		join t_attr a2 on a2.ck_id = tpa.ck_attr 
		join t_d_attr_data_type da on da.ck_id = a2.ck_d_data_type 
		where 
			tpa.ck_page = p.ck_id)::text, '{}')::jsonb)) as json 
from 
	t_page p 
join temp_tree_page ttp  
	on ttp.ck_id = p.ck_id 
left join t_page_action pav on 
	pav.ck_page = p.ck_id and pav.cr_type = 'view' 
left join t_page_action pae on 
	pae.ck_page = p.ck_id and pae.cr_type = 'edit' 
left join t_icon i on 
	i.ck_id = p.ck_icon
where p.cr_type = 2 and &FILTER`
	QUERY_SQL = `select 
	UPPER(q.ck_id) as ck_id, 
	q.ck_provider, 
	q.cc_query, 
	q.cr_type, 
	q.cr_access, 
	q.cn_action, 
	q.cr_cache, 
	q.cv_cache_key_param
from t_query q where &FILTER`
	QUERY_ACTION_SQL = `select distinct
	po.ck_id,
	pa.cn_action
from t_page_object po
join t_page p on p.ck_id = po.ck_page
join t_page_action pa on pa.ck_page = p.ck_id
where pa.cr_type = 'view' and &FILTER`
	MODIFY_SQL = `select po.ck_id, o.cv_modify, o.ck_provider
from t_page_object po
join t_page p
	on po.ck_page = p.ck_id
join t_object o
	on po.ck_object = o.ck_id
where o.cv_modify is not null and &FILTER`
	MODIFY_ACTION_SQL = `select distinct
	po.ck_id,
	pa.cn_action
from t_page_object po
join t_page p on p.ck_id = po.ck_page
join t_page_action pa on pa.ck_page = p.ck_id
where pa.cr_type = 'edit' and &FILTER`
	MESSAGE_SQL = `select m.ck_id,
	m.cr_type,
	m.cv_text
from t_message m
where &FILTER`
	PAGE_OBJECT_SQL = `select po.ck_id, pa.cn_action, pkg_json.f_get_object(po.ck_id) as json
from t_page_object po
join t_page p on p.ck_id = po.ck_page
join t_page_action pa on pa.ck_page = p.ck_id
where po.ck_id = :id and ((pa.cr_type is not null and pa.cr_type = 'view') or pa.cr_type is null)`
)

type AccessType int

const (
	FreeAccessType AccessType = iota
	SessionAccessType
	PoSessionAccessType
)

func AccessTypeFromString(str string) AccessType {
	switch str {
	case "free":
		return FreeAccessType
	case "session":
		return SessionAccessType
	default:
		return PoSessionAccessType
	}
}

var (
	SYS_SETTINGS_SQL_ALL   = strings.ReplaceAll(SYS_SETTINGS_SQL, "&FILTER", "true")
	PAGE_SQL_ALL           = strings.ReplaceAll(PAGE_SQL, "&FILTER", "true")
	QUERY_SQL_ALL          = strings.ReplaceAll(QUERY_SQL, "&FILTER", "true")
	QUERY_ACTION_SQL_ALL   = strings.ReplaceAll(QUERY_ACTION_SQL, "&FILTER", "true")
	MODIFY_SQL_ALL         = strings.ReplaceAll(MODIFY_SQL, "&FILTER", "true")
	MODIFY_ACTION_SQL_ALL  = strings.ReplaceAll(MODIFY_ACTION_SQL, "&FILTER", "true")
	MESSAGE_SQL_ALL        = strings.ReplaceAll(MESSAGE_SQL, "&FILTER", "true")
	FIND_SYS_SETTINGS_SQL  = strings.ReplaceAll(SYS_SETTINGS_SQL, "&FILTER", "s.ck_id = :id")
	FIND_PAGE_SQL          = strings.ReplaceAll(PAGE_SQL, "&FILTER", `(p.ck_id = :id or p.cv_url = :id)`)
	FIND_QUERY_SQL         = strings.ReplaceAll(QUERY_SQL, "&FILTER", "upper(q.ck_id) = :id")
	FIND_QUERY_ACTION_SQL  = strings.ReplaceAll(QUERY_ACTION_SQL, "&FILTER", "po.ck_id = :id")
	FIND_MODIFY_SQL        = strings.ReplaceAll(MODIFY_SQL, "&FILTER", "po.ck_id = :id")
	FIND_MODIFY_ACTION_SQL = strings.ReplaceAll(MODIFY_ACTION_SQL, "&FILTER", "po.ck_id = :id")
	FIND_MESSAGE_SQL       = strings.ReplaceAll(MESSAGE_SQL, "&FILTER", "m.ck_id = :id")
	ASSESS_DENIED          = assessDenied()
)

func assessDenied() (res map[string]any) {
	res = make(map[string]any)
	err := make(map[string]any)
	err["513"] = []string{}
	res["ck_id"] = ""
	res["cv_error"] = err
	return
}

const (
	MODIFY_QUERY                    = "MODIFY"
	GET_PAGE_2_QUERY                = "GETMETAMODELPAGE2.0"
	GET_PAGE_QUERY                  = "GETMETAMODELPAGE"
	GET_PAGE_OBJECT_QUERY           = "GETPAGEOBJECT"
	GET_PAGE_OBJECTS_QUERY          = "MTGETPAGEOBJECTS"
	META_RESET_CACHE_QUERY          = "METARESETCACHE"
	GET_SYS_SETTINGS_QUERY          = "MTGETSYSSETTINGS"
	MODIFY_DEFAULT_DEPARTMENT_QUERY = "MODIFYDEFAULTDEPARTMENT"
)
