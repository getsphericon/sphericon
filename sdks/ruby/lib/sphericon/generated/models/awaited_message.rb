# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Wait for event waits for an open or a click of the message a send Step sent to thisEnrollment (ADR 0124), with the meaning of a Branch's test of that message (ADR 0122): its firsthuman open or click, whenever it happened, one before the Enrollment reached the Step included. Ittakes `unknown` at once when the message went out untracked or its tracking was withdrawn since(ADR 0120), when the send Step was skipped and when the Enrollment never passed it, and at thetimeout, instead of `timedOut`, when its tracking was withdrawn during the wait. The Step must be asend Step that can come before the Wait for event: an email Step for `opened`, any send Step for`clicked`. A Step it names cannot be removed.
      class AwaitedMessage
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

        # Whether it waits for an open or a click of the message
        def engagement
          @backing_store.get("engagement")
        end

        def engagement=(value)
          @backing_store.set("engagement", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The send Step's id
        def step
          @backing_store.get("step")
        end

        def step=(value)
          @backing_store.set("step", value)
        end

        # Instantiates a new AwaitedMessage and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a awaited_message
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AwaitedMessage.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "engagement" => ->(n) { @backing_store.set("engagement", n.get_enum_value(Sphericon::Generated::Models::MessageEngagement)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AwaitedMessageKind)) },
            "step" => ->(n) { @backing_store.set("step", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("engagement", @backing_store.get("engagement"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_guid_value("step", @backing_store.get("step"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
