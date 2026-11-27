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
		return "OBXHnswFlags.None"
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
		varName := "object." + jsName(property)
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
		case model.PropertyTypeDate:
			// Milliseconds since epoch, accepting a JS Date object as well as a numeric timestamp
			str += fmt.Sprintf("const ms = %s instanceof Date ? %s.getTime() : %s;\n", varName, varName, varName)
			str += fmt.Sprintf("            fbb.addFieldInt64(%d, BigInt(ms));\n", property.FbSlot())
		case model.PropertyTypeDateNano:
			// Nanoseconds since epoch as bigint; no Date conversion (a Date can't hold nanosecond precision)
			str += fmt.Sprintf("fbb.addFieldInt64(%d, %s);\n", property.FbSlot(), varName)
		case model.PropertyTypeRelation:
			// To-one relation: the target ID is stored as an inline int64, but only if a target is set -
			// the property has the IndexPartialSkipZero flag, i.e. zero/absent means "no target".
			idVar := jsName(property) + "_targetId"
			return fmt.Sprint(
				"const ", idVar, " = ", varName, "?.targetId ?? BigInt(0);\n",
				"        if (", idVar, " !== BigInt(0)) {\n",
				"            fbb.addFieldInt64(", property.FbSlot(), ", ", idVar, ");\n",
				"        }")
		case model.PropertyTypeString, model.PropertyTypeFlex, model.PropertyTypeBoolVector,
			model.PropertyTypeByteVector, model.PropertyTypeShortVector, model.PropertyTypeIntVector,
			model.PropertyTypeLongVector, model.PropertyTypeFloatVector, model.PropertyTypeDoubleVector,
			model.PropertyTypeStringVector, model.PropertyTypeDateVector, model.PropertyTypeDateNanoVector:
			return "" // Not an inline field - see CreateOffsetProperty/AddFieldOffset
		default:
			panic("Unknown property type")
		}

		if !isId {
			str += "        }"
		}
		return str
	},

	"CreateOffsetProperty": func(property model.Property, emptyStringAsNull bool) string {
		offsetVar := jsName(property) + "_offset"
		fieldVar := "object." + jsName(property)

		// Null values are not written at all - the offset stays 0 and AddFieldOffset skips the field.
		// Without the guard, e.g. fbb.createString(null) would produce a corrupt offset that gets stored.
		var guarded = func(createExpr string) string {
			return fmt.Sprint("const ", offsetVar, " = ", fieldVar, " != null ? ", createExpr, " : 0;")
		}

		switch property.Type {
		case model.PropertyTypeString:
			if emptyStringAsNull {
				// Empty strings are not written either, so they read back as null (like in C++, not for vector elements)
				return fmt.Sprint("const ", offsetVar, " = ", fieldVar, " != null && ", fieldVar, " !== '' ? ",
					"fbb.createString(", fieldVar, ") : 0;")
			}
			return guarded(fmt.Sprint("fbb.createString(", fieldVar, ")"))
		case model.PropertyTypeByteVector:
			return guarded(fmt.Sprint("fbb.createByteVector(", fieldVar, ")"))
		case model.PropertyTypeFlex:
			// Flex data is stored as a byte vector holding FlexBuffers
			return guarded(fmt.Sprint("fbb.createByteVector(flexbuffers.encode(", fieldVar, "))"))
		case model.PropertyTypeStringVector:
			// The element strings must be created before the vector referring to them is started.
			return fmt.Sprint(
				"let ", offsetVar, " = 0;\n",
				"        if (", fieldVar, " != null) {\n",
				// Null elements are rejected: fbb.createString(null) would produce a corrupt offset that gets stored.
				"            const elementOffsets = ", fieldVar, ".map((s) => {\n",
				"                if (s == null) {\n",
				"                    throw new TypeError('", property.Entity.Name, ".", jsName(property),
				" must not contain null or undefined elements');\n",
				"                }\n",
				"                return fbb.createString(s);\n",
				"            });\n",
				"            fbb.startVector(4, elementOffsets.length, 4);\n",
				"            for (let i = elementOffsets.length - 1; i >= 0; i--) {\n",
				"                fbb.addOffset(elementOffsets[i]);\n",
				"            }\n",
				"            ", offsetVar, " = fbb.endVector();\n",
				"        }")
		case model.PropertyTypeBoolVector:
			return scalarVectorOffsetCode(property, 1, "fbb.addInt8(%s ? 1 : 0);")
		case model.PropertyTypeShortVector:
			return scalarVectorOffsetCode(property, 2, "fbb.addInt16(%s);")
		case model.PropertyTypeIntVector:
			return scalarVectorOffsetCode(property, 4, "fbb.addInt32(%s);")
		case model.PropertyTypeLongVector:
			return scalarVectorOffsetCode(property, 8, "fbb.addInt64(BigInt(%s));")
		case model.PropertyTypeFloatVector:
			return scalarVectorOffsetCode(property, 4, "fbb.addFloat32(%s);")
		case model.PropertyTypeDoubleVector:
			return scalarVectorOffsetCode(property, 8, "fbb.addFloat64(%s);")
		case model.PropertyTypeDateVector:
			// Elements of milliseconds since epoch, accepting JS Date objects as well as numeric timestamps
			return scalarVectorOffsetCode(property, 8,
				"const value = %s;\n                fbb.addInt64(BigInt(value instanceof Date ? value.getTime() : value));")
		case model.PropertyTypeDateNanoVector:
			// Elements of nanoseconds since epoch as bigints; no Date conversion (insufficient precision)
			return scalarVectorOffsetCode(property, 8, "fbb.addInt64(%s);")
		default:
			return ""
		}
	},

	"AddFieldOffset": func(property model.Property) string {
		offsetVarName := jsName(property) + "_offset"
		// Offset 0 means the value was null and thus must not be written (see CreateOffsetProperty).
		return fmt.Sprint("if (", offsetVarName, ") fbb.addFieldOffset(", property.FbSlot(), ", ", offsetVarName, ");")
	},

	"WriteGetAssignOffset": func(property model.Property) string {
		value, err := property.FbvTableOffset()
		if err != nil {
			panic(err)
		}
		offsetVarName := jsName(property) + "_offset"
		return fmt.Sprint("const ", offsetVarName, " = bb.__offset(bbPos, ", value, ");")
	},

	"ReadProperty": func(property model.Property) string {
		offsetVarName := jsName(property) + "_offset"
		assignLhs := "outObject." + jsName(property) + " = "

		// Integers are read according to the schema type's signedness, e.g. a ushort 65535 isn't read as -1.
		var unsigned = property.Flags&model.PropertyFlagUnsigned != 0

		// The expression to read the value from the buffer; only valid if the field is present (offset != 0).
		var readExpr string
		switch property.Type {
		case model.PropertyTypeBool:
			readExpr = fmt.Sprint("(bb.readInt8(bbPos + ", offsetVarName, ") ? true : false)")
		case model.PropertyTypeByte:
			readExpr = fmt.Sprint("bb.", intReadFunc(8, unsigned), "(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeShort:
			readExpr = fmt.Sprint("bb.", intReadFunc(16, unsigned), "(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeChar:
			readExpr = fmt.Sprint("bb.readInt16(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeInt:
			readExpr = fmt.Sprint("bb.", intReadFunc(32, unsigned), "(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeLong:
			readExpr = fmt.Sprint("bb.", intReadFunc(64, unsigned), "(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeFloat:
			readExpr = fmt.Sprint("bb.readFloat32(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeDouble:
			readExpr = fmt.Sprint("bb.readFloat64(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeString:
			readExpr = fmt.Sprint("bb.__string(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeDate:
			readExpr = fmt.Sprint("new Date(Number(bb.readInt64(bbPos + ", offsetVarName, ")))")
		case model.PropertyTypeDateNano:
			readExpr = fmt.Sprint("bb.readInt64(bbPos + ", offsetVarName, ")")
		case model.PropertyTypeRelation:
			// To-one relation: the ToOne field itself exists via the class-field initializer;
			// only its target ID is stored, with zero/absent meaning "no target".
			return fmt.Sprint("outObject.", jsName(property), ".targetId = ", offsetVarName,
				" ? bb.readInt64(bbPos + ", offsetVarName, ") : BigInt(0);")
		case model.PropertyTypeByteVector:
			// Copies the bytes, interpreting them according to the schema type: [ubyte] or [byte]
			var arrayType = "Int8Array"
			if isUnsignedVector(property) {
				arrayType = "Uint8Array"
			}
			return byteVectorReadCode(property,
				fmt.Sprint(assignLhs, "new ", arrayType, "(bb.bytes().subarray(start, start + len));"))
		case model.PropertyTypeFlex:
			return byteVectorReadCode(property, fmt.Sprint(
				"// Copy into a standalone buffer as flexbuffers reads from an ArrayBuffer\n",
				"            const flexBytes = new Uint8Array(bb.bytes().subarray(start, start + len));\n",
				"            ", assignLhs, "flexbuffers.toObject(flexBytes.buffer);"))
		case model.PropertyTypeStringVector:
			return vectorReadCode(property, 4, "bb.__string(%s)")
		case model.PropertyTypeBoolVector:
			return vectorReadCode(property, 1, "bb.readInt8(%s) ? true : false")
		case model.PropertyTypeShortVector:
			return vectorReadCode(property, 2, "bb."+intReadFunc(16, isUnsignedVector(property))+"(%s)")
		case model.PropertyTypeIntVector:
			return vectorReadCode(property, 4, "bb."+intReadFunc(32, isUnsignedVector(property))+"(%s)")
		case model.PropertyTypeLongVector:
			return vectorReadCode(property, 8, "bb."+intReadFunc(64, isUnsignedVector(property))+"(%s)")
		case model.PropertyTypeFloatVector:
			return vectorReadCode(property, 4, "bb.readFloat32(%s)")
		case model.PropertyTypeDoubleVector:
			return vectorReadCode(property, 8, "bb.readFloat64(%s)")
		case model.PropertyTypeDateVector:
			return vectorReadCode(property, 8, "new Date(Number(bb.readInt64(%s)))")
		case model.PropertyTypeDateNanoVector:
			return vectorReadCode(property, 8, "bb.readInt64(%s)")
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
		case model.PropertyTypeChar:
			// There's no dedicated char property class; IntProperty covers the integer conditions.
			return "IntProperty"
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
		case model.PropertyTypeDateNano:
			return "DateNanoProperty"
		case model.PropertyTypeFlex:
			return "FlexProperty"
		case model.PropertyTypeBoolVector:
			return "BoolVectorProperty"
		case model.PropertyTypeByteVector:
			return "ByteVectorProperty"
		case model.PropertyTypeShortVector:
			return "Int16VectorProperty"
		case model.PropertyTypeIntVector:
			return "Int32VectorProperty"
		case model.PropertyTypeLongVector:
			return "Int64VectorProperty"
		case model.PropertyTypeFloatVector:
			return "Float32VectorProperty"
		case model.PropertyTypeDoubleVector:
			return "Float64VectorProperty"
		case model.PropertyTypeStringVector:
			return "StringVectorProperty"
		case model.PropertyTypeDateVector:
			return "DateVectorProperty"
		case model.PropertyTypeDateNanoVector:
			return "DateNanoVectorProperty"
		case model.PropertyTypeRelation:
			// NOTE the RelationToOneProperty constructor additionally takes the type ID of the entity
			// declaring the property; the template appends it (see the IsRelationProperty usage).
			return "RelationToOneProperty"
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

	// ModelHasEntityFlags returns true if any entity has flags -
	// used to decide whether the OBXEntityFlags import is necessary in the model file.
	"ModelHasEntityFlags": func(m *model.ModelInfo) bool {
		for _, entity := range m.Entities {
			if entity.Flags != 0 {
				return true
			}
		}
		return false
	},

	// ModelHasFlex returns true if any entity generated in the current run (i.e. with Meta attached)
	// has a flex property - used to decide whether the flexbuffers import is necessary.
	"ModelHasFlex": func(m *model.ModelInfo) bool {
		for _, entity := range m.EntitiesWithMeta() {
			for _, property := range entity.Properties {
				if property.Type == model.PropertyTypeFlex {
					return true
				}
			}
		}
		return false
	},

	// ModelHasHnswDistanceType returns true if any property has an HNSW index with a distance type set -
	// used to decide whether the OBXVectorDistanceType import is necessary in the model file.
	"ModelHasHnswDistanceType": func(m *model.ModelInfo) bool {
		return modelHasHnsw(m, func(params *model.HnswParams) bool { return params.DistanceType != "" })
	},

	// ModelHasHnswFlags returns true if any property has an HNSW index with flags set -
	// used to decide whether the OBXHnswFlags import is necessary in the model file.
	"ModelHasHnswFlags": func(m *model.ModelInfo) bool {
		return modelHasHnsw(m, func(params *model.HnswParams) bool { return params.Flags != nil })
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

// modelHasHnsw returns true if any property in the model has HNSW params matching the given predicate.
// The model file covers all entities, so entities without Meta are included.
func modelHasHnsw(m *model.ModelInfo, predicate func(*model.HnswParams) bool) bool {
	for _, entity := range m.Entities {
		for _, property := range entity.Properties {
			if property.HnswParams != nil && predicate(property.HnswParams) {
				return true
			}
		}
	}
	return false
}

// jsName returns the name of the property's field in JS objects (and the base for local variable names).
// It differs from the property's name in the model if a name annotation renames the property in the database.
func jsName(property model.Property) string {
	if meta, ok := property.Meta.(interface{ JsName() string }); ok {
		return meta.JsName()
	}
	return property.Name
}

// scalarVectorOffsetCode builds the toFlatbuffers statements creating a FlatBuffers vector for a
// vector property with scalar elements of the given size (in bytes). addElement is a fmt-style
// pattern for the element-write statement(s), receiving the element expression; the loop runs in
// reverse order because FlatBuffers vectors are built back-to-front.
func scalarVectorOffsetCode(property model.Property, elemSize int, addElement string) string {
	offsetVar := jsName(property) + "_offset"
	fieldVar := "object." + jsName(property)
	return fmt.Sprint(
		"let ", offsetVar, " = 0;\n",
		"        if (", fieldVar, " != null) {\n",
		"            fbb.startVector(", elemSize, ", ", fieldVar, ".length, ", elemSize, ");\n",
		"            for (let i = ", fieldVar, ".length - 1; i >= 0; i--) {\n",
		"                ", fmt.Sprintf(addElement, fieldVar+"[i]"), "\n",
		"            }\n",
		"            ", offsetVar, " = fbb.endVector();\n",
		"        }")
}

// vectorReadCode builds the fromFlatbuffers statements reading a vector property into a JS array,
// or null if the field is absent. readElement is a fmt-style pattern for the element-read
// expression, receiving the element's buffer position.
func vectorReadCode(property model.Property, elemSize int, readElement string) string {
	offsetVar := jsName(property) + "_offset"
	outVar := "outObject." + jsName(property)
	var elemPos = "start + i"
	if elemSize > 1 {
		elemPos = fmt.Sprintf("start + i * %d", elemSize)
	}
	return fmt.Sprint(
		"if (", offsetVar, ") {\n",
		"            const len = bb.__vector_len(bbPos + ", offsetVar, ");\n",
		"            const start = bb.__vector(bbPos + ", offsetVar, ");\n",
		"            ", outVar, " = [];\n",
		"            for (let i = 0; i < len; i++) {\n",
		"                ", outVar, ".push(", fmt.Sprintf(readElement, elemPos), ");\n",
		"            }\n",
		"        } else {\n",
		"            ", outVar, " = null;\n",
		"        }")
}

// byteVectorReadCode builds the fromFlatbuffers statements for properties stored as a byte vector,
// assigning null if the field is absent. assignCode runs with the vector's start position and
// length in scope (const start/len) and must assign the property value.
func byteVectorReadCode(property model.Property, assignCode string) string {
	offsetVar := jsName(property) + "_offset"
	return fmt.Sprint(
		"if (", offsetVar, ") {\n",
		"            const start = bb.__vector(bbPos + ", offsetVar, ");\n",
		"            const len = bb.__vector_len(bbPos + ", offsetVar, ");\n",
		"            ", assignCode, "\n",
		"        } else {\n",
		"            outObject.", jsName(property), " = null;\n",
		"        }")
}

// isUnsignedVector returns true if the property is a vector of unsigned integers in the schema, e.g. [ushort].
func isUnsignedVector(property model.Property) bool {
	var meta, ok = property.Meta.(interface{ FbElementIsUnsigned() bool })
	return ok && meta.FbElementIsUnsigned()
}

// intReadFunc returns the name of the flatbuffers ByteBuffer function reading an integer of the given size.
func intReadFunc(bits int, unsigned bool) string {
	if unsigned {
		return fmt.Sprint("readUint", bits)
	}
	return fmt.Sprint("readInt", bits)
}
