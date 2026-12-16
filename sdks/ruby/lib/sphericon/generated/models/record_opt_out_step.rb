# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that records an Unsubscribe of the Contact's own Destination on a Channel from a Sending source (ADR 0277), exactly as an opt-out by any other route does: an Enrollment in an Automation it leaves ends, a Confirmation that `everything` withdraws is withdrawn, and the same Events follow. It is a Rule's Record opt-out Action with the Step's id beside it, and its `via` is `action`. When the source covers the Automation the Step runs in, the Step completes and the Enrollment ends as exited: no later Step runs. A Contact with no Destination on the Channel is skipped with `no_destination`, and the Enrollment goes on; an opt-out that already stands succeeds and changes nothing. There is no Step that lifts an opt-out.
      class RecordOptOutStep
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

        # The Channel whose Destination opts out; on Telegram the opt-out covers every bot of the Workspace, as one by any route does
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The Step's id
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # What the Contact leaves
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Instantiates a new RecordOptOutStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a record_opt_out_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RecordOptOutStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::ChannelStateChannel)) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSource.create_from_discriminator_value(pn) })) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::RecordOptOutStepType)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
