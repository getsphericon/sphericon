# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that notifies Members, as a request writes it
      class NotifyStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Step's id; omitted, the Step is given one
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. A Membership that is not the Workspace's is refused, so a draft naming a Member who left must drop them before it is saved again.
        def membership_ids
          @backing_store.get("membershipIds")
        end

        def membership_ids=(value)
          @backing_store.set("membershipIds", value)
        end

        # The author's text, Liquid in plain text, at most 1,000 characters: it names the Contact's fields and `event` (`event.action`, `event.properties.<key>`). A text that does not parse is refused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and never a link.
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

        # Instantiates a new NotifyStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a notify_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          NotifyStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "membershipIds" => ->(n) { @backing_store.set("membershipIds", n.get_collection_of_primitive_values(String)) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::NotifyStepInputType)) }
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
        end
      end
    end
  end
end
