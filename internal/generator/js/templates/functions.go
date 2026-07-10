/*
 * ObjectBox Generator - a build time tool for ObjectBox
 * Copyright (C) 2018-2024 ObjectBox Ltd. All rights reserved.
 * https://objectbox.io
 *
 * This file is part of ObjectBox Generator.
 *
 * ObjectBox Generator is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 * ObjectBox Generator is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with ObjectBox Generator.  If not, see <http://www.gnu.org/licenses/>.
 */

package templates

import (
	"fmt"
	"sort"
	"strings"
	"text/template"

	"github.com/objectbox/objectbox-generator/v4/internal/generator/model"
)

// cccToUc converts CapitalCamelCase to UPPER_CASE - only used converty Go PropertyFlags names to C/Core names.
// Note: this isn't library quality, e.g. only handles ascii letters.
func cccToUc(str string) string {
	var result string
	for _, char := range str {
		// if it's an uppercase character and not the first one, prepend an underscore ("space")
		if char >= 65 && char <= 90 && len(result) > 0 {
			result += "_"
		}
		result += strings.ToUpper(string(char))
	}
	return result
}

var funcMap = template.FuncMap{
	"PropTypeName": func(val model.PropertyType) string {
		return model.PropertyTypeNames[val]
	},
	"CorePropFlags": func(val model.PropertyFlags) string {
		var result []string

		// Get sorted flag names to avoid changes in the generated code. Go map iteration order is not guaranteed.
		for flag, name := range model.PropertyFlagNames {
			if val&flag != 0 { // if this flag is set
				result = append(result, "OBXPropertyFlags."+cccToUc(name))
			}
		}

		if len(result) > 1 {
			sort.Strings(result)
			// if there's more than one, we need to cast the result of their combination back to the right type
			return strings.Join(result, " | ")
		} else if len(result) > 0 {
			return result[0]
		}
		return ""
	},
	"CoreEntityFlags": func(val model.EntityFlags) string {
		var result []string

		// Get sorted flag names to avoid changes in the generated code. Go map iteration order is not guaranteed.
		for flag, name := range model.EntityFlagNames {
			if val&flag != 0 { // if this flag is set
				result = append(result, "OBXEntityFlags."+cccToUc(name))
			}
		}

		if len(result) > 1 {
			sort.Strings(result)
			// if there's more than one, we need to cast the result of their combination back to the right type
			return strings.Join(result, " | ")
		} else if len(result) > 0 {
			return result[0]
		}
		return ""
	},
	"CoreHnswFlags": func(val model.HnswFlags) string {
		var result []string

		// Get sorted flag names to avoid changes in the generated code. Go map iteration order is not guaranteed.
		for flag, name := range model.HnswFlagNames {
			if val&flag != 0 { // if this flag is set
				result = append(result, "OBXHnswFlags."+name)
			}
		}

		if len(result) > 1 {
			sort.Strings(result)
			// if there's more than one, we need to cast the result of their combination back to the right type
			return "(" + strings.Join(result, " | ") + ")"
		} else if len(result) > 0 {
			return result[0]
		}
		return "OBXHnswFlags.NONE"
	},
	"PrintComments": func(tabs int, comments []string) string {
		var result string
		for _, comment := range comments {
			result += "/// " + comment + "\n" + strings.Repeat("\t", tabs)
		}
		return result
	},
	"IsOptionalPtr": func(optional string) bool {
		return optional == "std::unique_ptr" || optional == "std::shared_ptr"
	},
	"ToUpper": strings.ToUpper,

	"AddField": func(property model.Property) string {
		varName := "object." + property.Name
		notSupportedComment := fmt.Sprint("// Not supported: ", model.PropertyTypeNames[property.Type])
		isId := (property.Flags & model.PropertyFlagId) != 0

		var str string

		if !isId {
			str += "if (" + varName + " != null) {\n            "
		}

		switch property.Type {
		case model.PropertyTypeBool:
			varVal := varName + " ? 1 : 0"
			str += fmt.Sprintf("fbb.addFieldInt8(%d, %s);\n", property.FbSlot(), varVal)
		case model.PropertyTypeByte:
			str += fmt.Sprintf("fbb.addFieldInt8(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeShort:
			str += fmt.Sprintf("fbb.addFieldInt16(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeChar:
			str += fmt.Sprintf("fbb.addFieldInt16(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeInt:
			str += fmt.Sprintf("fbb.addFieldInt32(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeLong:
			varValue := varName
			if isId {
				varValue = varName + " ?? BigInt(0)"
			}
			str += fmt.Sprintf("fbb.addFieldInt64(%d, %s);\n", property.FbSlot(), varValue)
		case model.PropertyTypeFloat:
			str += fmt.Sprintf("fbb.addFieldFloat32(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeDouble:
			str += fmt.Sprintf("fbb.addFieldFloat64(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeString:
			return "" // Not an inline field
		case model.PropertyTypeDate:
			str += fmt.Sprintf("fbb.addFieldInt64(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeRelation:
			// To-one relation: the target ID is stored as an inline int64, but only if a target is set -
			// the property has the IndexPartialSkipZero flag, i.e. zero/absent means "no target".
			idVar := property.Name + "_targetId"
			return fmt.Sprint(
				"const ", idVar, " = ", varName, "?.targetId ?? BigInt(0);\n",
				"        if (", idVar, " !== BigInt(0)) {\n",
				"            fbb.addFieldInt64(", property.FbSlot(), ", ", idVar, ");\n",
				"        }")
		case model.PropertyTypeDateNano:
			str += notSupportedComment
		case model.PropertyTypeByteVector:
			return "" // Not an inline field
		case model.PropertyTypeFloatVector:
			return "" // Not an inline field
		case model.PropertyTypeStringVector:
			return "" // Not an inline field
		default:
			panic("Unknown property type")
		}

		if !isId {
			str += "        }"
		}
		return str
	},

	"CreateOffsetProperty": func(property model.Property) string {
		offsetVar := property.Name + "_offset"
		fieldVar := "object." + property.Name

		// Null values are not written at all - the offset stays 0 and AddFieldOffset skips the field.
		// Without the guard, e.g. fbb.createString(null) would produce a corrupt offset that gets stored.
		var guarded = func(createExpr string) string {
			return fmt.Sprint("const ", offsetVar, " = ", fieldVar, " != null ? ", createExpr, " : 0;")
		}

		switch property.Type {
		case model.PropertyTypeString:
			return guarded(fmt.Sprint("fbb.createString(", fieldVar, ")"))
		case model.PropertyTypeByteVector:
			return guarded(fmt.Sprint("fbb.createByteVector(Uint8Array.from(", fieldVar, "))"))
		case model.PropertyTypeFloatVector:
			return guarded(fmt.Sprint("fbb.createByteVector(new Uint8Array(Float32Array.from(", fieldVar, ")))"))
		case model.PropertyTypeStringVector:
			return "" // TODO: string vectors not supported right now
		default:
			return ""
		}
	},

	"AddFieldOffset": func(property model.Property) string {
		offsetVarName := property.Name + "_offset"
		// Offset 0 means the value was null and thus must not be written (see CreateOffsetProperty).
		return fmt.Sprint("if (", offsetVarName, ") fbb.addFieldOffset(", property.FbSlot(), ", ", offsetVarName, ");")
	},

	"WriteGetAssignOffset": func(property model.Property) string {
		value, err := property.FbvTableOffset()
		if err != nil {
			panic(err)
		}
		offsetVarName := property.Name + "_offset"
		return fmt.Sprint("const ", offsetVarName, " = bb.__offset(bbPos, ", value, ");")
	},

	"ReadProperty": func(property model.Property) string {
		offsetVarName := property.Name + "_offset"
		assignLhs := "outObject." + property.Name + " = "

		// The expression to read the value from the buffer; only valid if the field is present (offset != 0).
		var readExpr string
		switch property.Type {
		case model.PropertyTypeBool:
			readExpr = fmt.Sprint("(bb.readInt8(bbPos + ", offsetVarName, ") ? true : false)")
		case model.PropertyTypeByte:
			readExpr = fmt.Sprint("bb.readInt8(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeShort:
			readExpr = fmt.Sprint("bb.readInt16(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeChar:
			readExpr = fmt.Sprint("bb.readInt16(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeInt:
			readExpr = fmt.Sprint("bb.readInt32(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeLong:
			readExpr = fmt.Sprint("bb.readInt64(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeFloat:
			readExpr = fmt.Sprint("bb.readFloat32(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeDouble:
			readExpr = fmt.Sprint("bb.readFloat64(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeString:
			readExpr = fmt.Sprint("bb.__string(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeDate:
			readExpr = fmt.Sprint("bb.readInt64(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeRelation:
			// To-one relation: the ToOne field itself exists via the class-field initializer;
			// only its target ID is stored, with zero/absent meaning "no target".
			return fmt.Sprint("outObject.", property.Name, ".targetId = ", offsetVarName,
				" ? bb.readInt64(bbPos + ", offsetVarName, ") : BigInt(0);")
		case model.PropertyTypeDateNano:
			return fmt.Sprint("// ", assignLhs, "PropertyTypeDateNano") // TODO
		case model.PropertyTypeByteVector:
			return fmt.Sprint("// ", assignLhs, "PropertyTypeByteVector") // TODO
		case model.PropertyTypeFloatVector:
			return fmt.Sprint("// ", assignLhs, "PropertyTypeFloatVector") // TODO
		case model.PropertyTypeStringVector:
			return fmt.Sprint("// ", assignLhs, "PropertyTypeStringVector") // TODO
		default:
			return ""
		}

		// An absent field (offset 0) means the value was null when stored; reading it anyway would return
		// garbage from an unrelated buffer position. The ID property is the exception: it can't be null,
		// so it defaults to 0 (e.g. reads of "shallow" ID-only buffers must yield a usable ID).
		defaultValue := "null"
		if property.IsIdProperty() {
			defaultValue = "BigInt(0)"
		}
		return fmt.Sprint(assignLhs, offsetVarName, " ? ", readExpr, " : ", defaultValue, ";")
	},

	"OBXTypeToJSPropertyType": func(propertyType model.PropertyType) string {
		switch propertyType {
		case model.PropertyTypeBool:
			return "BoolProperty"
		case model.PropertyTypeByte:
			return "ByteProperty"
		case model.PropertyTypeShort:
			return "ShortProperty"
		case model.PropertyTypeInt:
			return "IntProperty"
		case model.PropertyTypeLong:
			return "LongProperty"
		case model.PropertyTypeFloat:
			return "FloatProperty"
		case model.PropertyTypeDouble:
			return "DoubleProperty"
		case model.PropertyTypeString:
			return "StringProperty"
		case model.PropertyTypeDate:
			return "DateProperty"
		case model.PropertyTypeFloatVector:
			return "Float32VectorProperty"
		case model.PropertyTypeRelation:
			// NOTE the RelationToOneProperty constructor additionally takes the type ID of the entity
			// declaring the property; the template appends it (see the IsRelationProperty usage).
			return "RelationToOneProperty"
		// case model.PropertyTypeDateNano:
		// 	return "bigint" // or Date?
		// case model.PropertyTypeByteVector, model.PropertyTypeFloatVector, model.PropertyTypeStringVector:
		// 	return "Array" // or specific type?
		default:
			panic("Unknown property type")
		}
	},

	"IsIdPropertyFlagPresent": func(flags model.PropertyFlags) bool {
		return flags&model.PropertyFlagId != 0
	},

	// IsRelationProperty returns true for to-one relation properties (not standalone relations).
	"IsRelationProperty": func(property model.Property) bool {
		return property.Type == model.PropertyTypeRelation
	},

	// EntityHasRelations returns true if the entity has any to-one relation property or standalone relation.
	"EntityHasRelations": entityHasRelations,

	// RelationImports returns the relation classes used by the entities generated in the current run
	// (i.e. with Meta attached), e.g. "ToOne, ToMany", or "" if there are no relations;
	// used to import only the classes actually in use.
	"RelationImports": func(m *model.ModelInfo) string {
		var toOne, toMany bool
		for _, entity := range m.EntitiesWithMeta() {
			if len(entity.Relations) > 0 {
				toMany = true
			}
			for _, property := range entity.Properties {
				if property.Type == model.PropertyTypeRelation {
					toOne = true
				}
			}
		}
		var imports []string
		if toOne {
			imports = append(imports, "ToOne")
		}
		if toMany {
			imports = append(imports, "ToMany")
		}
		return strings.Join(imports, ", ")
	},
}

func entityHasRelations(entity *model.Entity) bool {
	if len(entity.Relations) > 0 {
		return true
	}
	for _, property := range entity.Properties {
		if property.Type == model.PropertyTypeRelation {
			return true
		}
	}
	return false
}
