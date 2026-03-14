(function_declaration
  name: (identifier) @name
  parameters: (formal_parameters) @signature
  body: (statement_block) @body) @function

(method_definition
  name: (property_identifier) @name
  parameters: (formal_parameters) @signature
  body: (statement_block) @body) @method

(class_declaration
  name: (type_identifier) @name
  body: (class_body) @body) @class

(interface_declaration
  name: (type_identifier) @name
  body: (interface_body) @body) @interface

(call_expression
  function: (identifier) @callee_name) @call

(call_expression
  function: (member_expression
    object: (identifier) @callee_receiver
    property: (property_identifier) @callee_name)) @method_call

(if_statement) @branch
(for_statement) @branch
(for_in_statement) @branch
