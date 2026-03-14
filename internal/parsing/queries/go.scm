(function_declaration
  name: (identifier) @name
  parameters: (parameter_list) @signature
  body: (block) @body) @function

(method_declaration
  receiver: (parameter_list) @receiver
  name: (field_identifier) @name
  parameters: (parameter_list) @signature
  body: (block) @body) @method

(type_declaration
  (type_spec
    name: (type_identifier) @name
    type: (struct_type) @body)) @struct

(type_declaration
  (type_spec
    name: (type_identifier) @name
    type: (interface_type) @body)) @interface

(call_expression
  function: (identifier) @callee_name) @call

(call_expression
  function: (selector_expression
    operand: (identifier) @callee_receiver
    field: (field_identifier) @callee_name)) @method_call

(if_statement) @branch
(for_statement) @branch
(expression_case) @branch
(type_case) @branch
(default_case) @branch
(communication_case) @branch
