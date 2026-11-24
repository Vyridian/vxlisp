package vx_core

import (
	"testing"
)

func Test_stringn_display_from_any(
	t *testing.T) {
	var path string = "stringn-display-from-any"
	var type_typemap *Type_typemap = V_typemap_from_listtype(
		[]*Type_type{
			T_string})
	var type_constmap *Type_constmap = V_constmap_from_listconst(
		[]*Type_const{
			V_const_from_any(
				C_false.P_any)})
	var type_anymap *Type_anymap = V_anymap_from_listkey_listany(
		[]string{
			"false"},
		[]*Type_any{
			C_false.P_any})
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	type_package.P_typemap = type_typemap
	type_package.P_constmap = type_constmap
	type_package.P_anymap = type_anymap
	var type_packagemap *Type_packagemap = V_packagemap_from_listpackage(
		[]*Type_package{
			type_package})
	var type_project *Type_project = V_create_project()
	type_project.P_packagemap = type_packagemap
	var listany []*Type_any = []*Type_any{
		T_any.P_any,
		E_any,
		A_string_cast_stringn(
			"Hello World"),
		A_stringlist_from_liststringn(
			[]string{
				"Hello",
				"World"}),
		A_stringmap_from_liststringn(
			[]string{
				":a", "1",
				":b", "2"}),
		A_anylist_from_listany(
			[]*Type_any{
				A_string_cast_stringn(
					"Hello"),
				A_string_cast_stringn(
					"World")}),
		A_cast_anymap(
			V_anymap_from_listkey_listany(
				[]string{
					"a",
					"b"},
				[]*Type_any{
					A_string_cast_stringn(
						"Hello"),
					A_string_cast_stringn(
						"World")})),
		type_typemap.P_any,
		type_constmap.P_any,
		type_package.P_any,
		type_project.P_any,
		A_cast_var(
			V_var_new_from_namen_type(
				"myvar",
				T_string))}
	var actualn = ""
	for _, type_any := range listany {
		var type_type = V_type_from_any(type_any)
		actualn += "" +
			"// :" + type_type.P_name +
			"\n" + V_stringn_display_from_any(type_any) +
			"\n"
	}
	V_test_from_file(
		t,
		path,
		actualn)
}

func Test_code_from_any(
	t *testing.T) {
	var path = "code-from-any"
	//println(path)
	var listany []*Type_any = []*Type_any{
		T_any.P_any,
		E_any,
		T_type.P_any,
		E_type.P_any,
		T_const.P_any,
		E_const.P_any}
	var listlang []*Type_lang = V_test_listlang()
	var type_scope *Type_scope = V_test_scope()
	type_scope.P_lang = C_lang_go
	for _, type_lang := range listlang {
		type_scope.P_lang = type_lang
		var actualn = "" +
			"\n// :" + V_namen_from_lang(
			type_lang)
		for _, type_any := range listany {
			actualn += "" +
				"\n" +
				V_code_any(
					type_scope,
					0,
					path,
					type_any) +
				"\n"
		}
		V_test_from_file(
			t,
			path+
				"-"+
				V_namen_from_lang(
					type_lang),
			actualn)
	}
}

func Test_const_declare_false(
	t *testing.T) {
	var path string = "const-declare-false"
	//println(path)
	var mapactualn map[string]string = A_const_declare_x(
		V_const_from_any(
			C_false.P_any))
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_if_from_type_if_then(
	t *testing.T) {
	var path string = "if-from-type-if-then"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_java,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var boolean1_var = V_var_new_from_namen_type(
		"var1",
		T_booleann)
	var actualn = ""
	for _, type_lang := range listlang {
		type_scope.P_lang = type_lang
		var type_any = A_if_from_type_if_then( // if var1 {
			T_boolean,
			boolean1_var.P_any,
			E_any)
		actualn += "" +
			"\n// :" + V_namen_from_lang(type_lang) +
			V_code_any(
				type_scope,
				0,
				"",
				type_any)
	}
	V_test_from_file(
		t,
		path,
		actualn)
}

func Test_type_declare_constructor(
	t *testing.T) {
	var path string = "type-declare-constructor"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			T_any,
			C_enum_constructor)}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(
			type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = "" +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
		V_test_from_file(
			t,
			path+
				"-"+
				langname,
			actualn)
	}
}

func Test_type_declare_create(
	t *testing.T) {
	var path string = "type-declare-create"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			T_any,
			C_enum_create)}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = "" +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
		V_test_from_file(
			t,
			path+
				"-"+
				langname,
			actualn)
	}
}

func Test_type_declare_initialize(
	t *testing.T) {
	var path string = "type-declare-initialize"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			T_any,
			C_enum_initialize)}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = "" +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
		V_test_from_file(
			t,
			path+
				"-"+
				langname,
			actualn)
	}
}

func Test_type_declare_shutdown(
	t *testing.T) {
	var path string = "type-declare-shutdown"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			T_any,
			C_enum_shutdown)}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = "" +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
		V_test_from_file(
			t,
			path+
				"-"+
				langname,
			actualn)
	}
}

func Test_type_declare_struct(
	t *testing.T) {
	var path string = "type-declare-struct"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			T_any,
			C_enum_struct),
		A_type_declare_new_from_type_part(
			T_boolean,
			C_enum_struct),
		A_type_declare_new_from_type_part(
			T_float,
			C_enum_struct),
		A_type_declare_new_from_type_part(
			T_generic,
			C_enum_struct),
		A_type_declare_new_from_type_part(
			T_int,
			C_enum_struct),
		A_type_declare_new_from_type_part(
			T_string,
			C_enum_struct),
		A_type_declare_new_from_type_part(
			T_type,
			C_enum_struct)}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(
			type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = "" +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
		V_test_from_file(
			t,
			path+
				"-"+
				langname,
			actualn)
	}
}

func Test_type_declare_startup(
	t *testing.T) {
	var path string = "type-declare-startup"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			T_any,
			C_enum_startup)}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(
			type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = "" +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
		V_test_from_file(
			t,
			path+
				"-"+
				langname,
			actualn)
	}
}

func Test_var_declare(
	t *testing.T) {
	var path string = "var-declare"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var immutable_booleann1_var = V_var_new_from_namen_type(
		"immutable_booleann",
		T_booleann)
	var mutable_booleann1_var = V_var_new_mutable_from_namen_type(
		"mutable_booleann",
		T_booleann)
	var default_any_var = V_var_new_mutable_from_namen_type(
		"default_any",
		T_any)
	var nullable_any_var = V_var_new_mutable_nullable_from_namen_type(
		"nullable_any",
		T_any)
	var listany []*Type_any = []*Type_any{
		A_var_declare(
			immutable_booleann1_var,
			E_any),
		A_var_declare(
			mutable_booleann1_var,
			E_any),
		A_var_declare(
			default_any_var,
			E_any),
		A_var_declare(
			nullable_any_var,
			E_type.P_any)}
	var actualn = ""
	for _, type_lang := range listlang {
		type_scope.P_lang = type_lang
		actualn += "" +
			"\n// :" + V_namen_from_lang(type_lang) +
			V_code_from_listany(
				type_scope,
				0,
				"",
				listany)
	}
	V_test_from_file(
		t,
		path,
		actualn)
}

func Test_type_declare_any(
	t *testing.T) {
	var path string = "type-declare-any"
	var mapactualn map[string]string = A_type_declare_x(
		T_any)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_generic(
	t *testing.T) {
	var path string = "type-declare-generic"
	var mapactualn map[string]string = A_type_declare_x(
		T_generic)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_global(
	t *testing.T) {
	var path string = "type-declare-global"
	var mapactualn map[string]string = A_type_declare_x(
		T_global)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_string(
	t *testing.T) {
	var path string = "type-declare-string"
	var mapactualn map[string]string = A_type_declare_x(
		T_string)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_type(
	t *testing.T) {
	var path string = "type-declare-type"
	var mapactualn map[string]string = A_type_declare_x(
		T_type)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_var(
	t *testing.T) {
	var path string = "type-declare-var"
	var mapactualn map[string]string = A_type_declare_x(
		T_var)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_varlist(
	t *testing.T) {
	var path string = "type-declare-varlist"
	var mapactualn map[string]string = A_type_declare_x(
		T_varlist)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_type_declare_varmap(
	t *testing.T) {
	var path string = "type-declare-varmap"
	var mapactualn map[string]string = A_type_declare_x(
		T_varmap)
	V_test_file_from_testnamen_mapactualn(
		t,
		path,
		mapactualn)
}

func Test_package_declare(
	t *testing.T) {
	var path string = "package-declare"
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var listenum []*Type_enum = []*Type_enum{
		C_enum_func,
		C_enum_struct,
		C_enum_const_startup,
		C_enum_t,
		C_enum_e,
		C_enum_c,
		C_enum_startup}
	var type_typemap *Type_typemap = V_typemap_from_listtype(
		[]*Type_type{
			T_boolean,
			T_string})
	var type_constmap *Type_constmap = V_constmap_from_listconst(
		[]*Type_const{
			V_const_from_any(
				C_false.P_any)})
	var listkey []string = []string{
		"false"}
	var listany []*Type_any = []*Type_any{
		C_false.P_any}
	var type_anymap *Type_anymap = V_anymap_from_listkey_listany(
		listkey,
		listany)
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	type_package.P_typemap = type_typemap
	type_package.P_constmap = type_constmap
	type_package.P_anymap = type_anymap
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	for _, type_enum := range listenum {
		for _, type_lang := range listlang {
			var langname string = V_stringn_cast_string(
				type_lang.P_name)
			type_scope.P_lang = type_lang
			var partname string = ""
			switch type_enum {
			case C_enum_func:
				partname = "func"
			case C_enum_struct:
				partname = "struct"
			case C_enum_const_startup:
				partname = "const-startup"
			case C_enum_t:
				partname = "t"
			case C_enum_e:
				partname = "e"
			case C_enum_c:
				partname = "c"
			case C_enum_startup:
				partname = "startup"
			}
			var subpath string = path +
				"-" +
				partname +
				"-" +
				langname
			var type_any *Type_any = A_package_declare_new_from_package_part(
				type_package,
				type_enum)
			var actualn = V_code_any(
				type_scope,
				0,
				subpath,
				type_any)
			V_test_from_file(
				t,
				subpath,
				actualn)
		}
	}
}

func V_test_listlang() []*Type_lang {
	var output = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	return output
}

func V_test_scope() *Type_scope {
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var output *Type_scope = V_create_scope()
	output.P_package = type_package
	return output
}

func A_const_declare_x(
	type_const *Type_const) map[string]string {
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var listany []*Type_any = []*Type_any{
		A_const_declare_new_from_const_part(
			type_const,
			C_enum_const_startup),
		A_const_declare_new_from_const_part(
			type_const,
			C_enum_c)}
	var output map[string]string = map[string]string{}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(
			type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = V_code_from_listany(
			type_scope,
			0,
			"",
			listany)
		output[langname] = actualn
	}
	return output
}

func A_type_declare_x(
	type_type *Type_type) map[string]string {
	var type_package *Type_package = V_create_package()
	type_package.P_path = "vx/core"
	var type_scope *Type_scope = V_create_scope()
	type_scope.P_package = type_package
	var listlang = []*Type_lang{
		C_lang_go,
		C_lang_swift}
	var listany []*Type_any = []*Type_any{
		A_type_declare_new_from_type_part(
			type_type,
			E_enum),
		A_type_declare_new_from_type_part(
			type_type,
			C_enum_t),
		A_type_declare_new_from_type_part(
			type_type,
			C_enum_e)}
	var output map[string]string = map[string]string{}
	for _, type_lang := range listlang {
		var langname string = V_stringn_cast_string(
			type_lang.P_name)
		type_scope.P_lang = type_lang
		var actualn = V_code_from_listany(
			type_scope,
			0,
			"",
			listany)
		output[langname] = actualn
	}
	return output
}
