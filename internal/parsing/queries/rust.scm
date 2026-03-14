(function_item
  name: (identifier) @name
  parameters: (parameters) @signature
  body: (block) @body) @function

(impl_item
  type: (type_identifier) @name
  body: (declaration_list
    (function_item
      name: (identifier) @name
      parameters: (parameters) @signature
      body: (block) @body) @method))

(struct_item
  name: (type_identifier) @name
  body: (field_declaration_list) @body) @struct

(trait_item
  name: (type_identifier) @name
  body: (declaration_list) @body) @interface

(call_expression
  function: (identifier) @callee_name) @call

(call_expression
  function: (field_expression
    value: (identifier) @callee_receiver
    field: (field_identifier) @callee_name)) @method_call

(if_expression) @branch
(for_expression) @branch
(match_expression) @branch
