# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Email delivery and engagement for this Automation.
      class AutomationEmailFigures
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

        # Outbound messages with a bounce stamp.
        def bounced
          @backing_store.get("bounced")
        end

        def bounced=(value)
          @backing_store.set("bounced", value)
        end

        # Outbound messages captured by a Test inbox.
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # The channel property
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Human click Events on this Channel, including repeated clicks.
        def clicks
          @backing_store.get("clicks")
        end

        def clicks=(value)
          @backing_store.set("clicks", value)
        end

        # Outbound messages with a complaint stamp.
        def complained
          @backing_store.get("complained")
        end

        def complained=(value)
          @backing_store.set("complained", value)
        end

        # Outbound messages with a provider delivery stamp, excluding Test inbox captures.
        def delivered
          @backing_store.get("delivered")
        end

        def delivered=(value)
          @backing_store.set("delivered", value)
        end

        # Machine open Events, including repeats.
        def machine_opens
          @backing_store.get("machineOpens")
        end

        def machine_opens=(value)
          @backing_store.set("machineOpens", value)
        end

        # Human open Events, including repeats.
        def opens
          @backing_store.get("opens")
        end

        def opens=(value)
          @backing_store.set("opens", value)
        end

        # Outbound messages answered by an opt-out. The count survives a Contact's Erasure.
        def unsubscribed
          @backing_store.get("unsubscribed")
        end

        def unsubscribed=(value)
          @backing_store.set("unsubscribed", value)
        end

        # Instantiates a new AutomationEmailFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_email_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationEmailFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bounced" => ->(n) { @backing_store.set("bounced", n.get_number_value) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_number_value) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::AutomationEmailFiguresChannel)) },
            "clicks" => ->(n) { @backing_store.set("clicks", n.get_number_value) },
            "complained" => ->(n) { @backing_store.set("complained", n.get_number_value) },
            "delivered" => ->(n) { @backing_store.set("delivered", n.get_number_value) },
            "machineOpens" => ->(n) { @backing_store.set("machineOpens", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "opens" => ->(n) { @backing_store.set("opens", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "unsubscribed" => ->(n) { @backing_store.set("unsubscribed", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("bounced", @backing_store.get("bounced"))
          writer.write_number_value("captured", @backing_store.get("captured"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_number_value("clicks", @backing_store.get("clicks"))
          writer.write_number_value("complained", @backing_store.get("complained"))
          writer.write_number_value("delivered", @backing_store.get("delivered"))
          writer.write_object_value("machineOpens", @backing_store.get("machineOpens"))
          writer.write_object_value("opens", @backing_store.get("opens"))
          writer.write_number_value("unsubscribed", @backing_store.get("unsubscribed"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
