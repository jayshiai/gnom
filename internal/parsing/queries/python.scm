(function_definition
  name: (identifier) @name
  parameters: (parameters) @signature
  body: (block) @body) @function

(class_definition
  name: (identifier) @name
  body: (block) @body) @class

(call
  function: (identifier) @callee_name) @call

(call
  function: (attribute
    object: (identifier) @callee_receiver
    attribute: (identifier) @callee_name)) @method_call

(if_statement) @branch
(for_statement) @branch
(while_statement) @branch
