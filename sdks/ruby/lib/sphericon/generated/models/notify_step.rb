# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that mails chosen Members of the Workspace a Notice about the Contact, from the System sender, in a fixed frame that names the Automation, the Contact and links to the Contact (ADR 0125). It is a Rule's Notify Action with the Step's id beside it. The Notice is queued with the Enrollment's move and delivered off it: an exit right after the Step cannot recall it and a failed delivery never fails the Enrollment. Over the Workspace's hourly cap, with no Member left or with no System sender, the Step is skipped with `notify_cap`, `no_members` or `no_system_sender`; where the text cannot be rendered with the Contact's data (it goes past what a render may do), with `render_failed`. The Enrollment goes on in every case.
      class NotifyStep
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

        # The Step's id
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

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

        # Instantiates a new NotifyStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a notify_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          NotifyStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "membershipIds" => ->(n) { @backing_store.set("membershipIds", n.get_collection_of_primitive_values(String)) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::NotifyStepType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_collection_of_primitive_values("membershipIds", @backing_store.get("membershipIds"))
          writer.write_string_value("text", @backing_store.get("text"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
