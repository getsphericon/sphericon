# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why the app cannot take a Provider's setup schema; the console words each itself.
      ProviderSchemaProblem = {
        DoesNotCompile: "doesNotCompile",
        TooLarge: "tooLarge",
        RootNotObject: "rootNotObject",
        RootNotClosed: "rootNotClosed",
        PropertyNotString: "propertyNotString",
        PropertyNameNotPlain: "propertyNameNotPlain",
        RequiredNotDeclared: "requiredNotDeclared"
      }.freeze
    end
  end
end
