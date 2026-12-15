# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An Action that mails chosen Members of the Workspace a Notice about the Contact, from theSystem sender, in a fixed frame that names the Rule, the Contact and links to the Contact. Therecipients are Memberships, never addresses: a Member who left the Workspace stops getting it.Over the Workspace's hourly cap, with no Member left, with no System sender or with a text thatcannot be rendered with the Contact's data, the Action is skipped, with `notify_cap`,`no_members`, `no_system_sender` or `render_failed`.
      class NotifyAction
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
        def membership_ids
          @backing_store.get("membershipIds")
        end

        def membership_ids=(value)
          @backing_store.set("membershipIds", value)
        end

        # The author's text, Liquid in plain text that names the Contact's fields and `event`
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new NotifyAction and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a notify_action
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          NotifyAction.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "membershipIds" => ->(n) { @backing_store.set("membershipIds", n.get_collection_of_primitive_values(String)) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::NotifyActionType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_primitive_values("membershipIds", @backing_store.get("membershipIds"))
          writer.write_string_value("text", @backing_store.get("text"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
