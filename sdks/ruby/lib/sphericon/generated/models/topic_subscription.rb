# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The desired settings and last confirmed state of a topic.
      class TopicSubscription
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The active property
        def active
          @backing_store.get("active")
        end

        def active=(value)
          @backing_store.set("active", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The canActivate property
        def can_activate
          @backing_store.get("canActivate")
        end

        def can_activate=(value)
          @backing_store.set("canActivate", value)
        end

        # The canRemove property
        def can_remove
          @backing_store.get("canRemove")
        end

        def can_remove=(value)
          @backing_store.set("canRemove", value)
        end

        # The desiredActive property
        def desired_active
          @backing_store.get("desiredActive")
        end

        def desired_active=(value)
          @backing_store.set("desiredActive", value)
        end

        # The displayName property
        def display_name
          @backing_store.get("displayName")
        end

        def display_name=(value)
          @backing_store.set("displayName", value)
        end

        # The id property
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # What an account check found standing in the account's way.
        def issue
          @backing_store.get("issue")
        end

        def issue=(value)
          @backing_store.set("issue", value)
        end

        # False when the service no longer offers the topic: it cannot be changed, only removed here,and the service may keep the registration it made.
        def offered
          @backing_store.get("offered")
        end

        def offered=(value)
          @backing_store.set("offered", value)
        end

        # Write-only account settings. Field names come from the installed Provider manifest.
        def parameters
          @backing_store.get("parameters")
        end

        def parameters=(value)
          @backing_store.set("parameters", value)
        end

        # The parametersSchema property
        def parameters_schema
          @backing_store.get("parametersSchema")
        end

        def parameters_schema=(value)
          @backing_store.set("parametersSchema", value)
        end

        # The state property
        def state
          @backing_store.get("state")
        end

        def state=(value)
          @backing_store.set("state", value)
        end

        # Instantiates a new TopicSubscription and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a topic_subscription
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TopicSubscription.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "active" => ->(n) { @backing_store.set("active", n.get_boolean_value) },
            "canActivate" => ->(n) { @backing_store.set("canActivate", n.get_boolean_value) },
            "canRemove" => ->(n) { @backing_store.set("canRemove", n.get_boolean_value) },
            "desiredActive" => ->(n) { @backing_store.set("desiredActive", n.get_boolean_value) },
            "displayName" => ->(n) { @backing_store.set("displayName", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "issue" => ->(n) { @backing_store.set("issue", n.get_enum_value(Sphericon::Generated::Models::ConnectionCheckIssue)) },
            "offered" => ->(n) { @backing_store.set("offered", n.get_boolean_value) },
            "parameters" => ->(n) { @backing_store.set("parameters", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionSettings.create_from_discriminator_value(pn) })) },
            "parametersSchema" => ->(n) { @backing_store.set("parametersSchema", n.get_string_value) },
            "state" => ->(n) { @backing_store.set("state", n.get_enum_value(Sphericon::Generated::Models::TopicSubscriptionState)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("active", @backing_store.get("active"))
          writer.write_boolean_value("canActivate", @backing_store.get("canActivate"))
          writer.write_boolean_value("canRemove", @backing_store.get("canRemove"))
          writer.write_boolean_value("desiredActive", @backing_store.get("desiredActive"))
          writer.write_string_value("displayName", @backing_store.get("displayName"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("issue", @backing_store.get("issue"))
          writer.write_boolean_value("offered", @backing_store.get("offered"))
          writer.write_object_value("parameters", @backing_store.get("parameters"))
          writer.write_string_value("parametersSchema", @backing_store.get("parametersSchema"))
          writer.write_enum_value("state", @backing_store.get("state"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
