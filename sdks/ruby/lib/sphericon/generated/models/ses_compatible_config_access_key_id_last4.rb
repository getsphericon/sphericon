# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes SesCompatibleConfigAccessKeyIdLast4Member1, string
      class SesCompatibleConfigAccessKeyIdLast4
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type SesCompatibleConfigAccessKeyIdLast4Member1
        def ses_compatible_config_access_key_id_last4_member1
          @backing_store.get("SesCompatibleConfig_accessKeyIdLast4Member1")
        end

        def ses_compatible_config_access_key_id_last4_member1=(value)
          @backing_store.set("SesCompatibleConfig_accessKeyIdLast4Member1", value)
        end

        # Composed type representation for type string
        def string
          @backing_store.get("string")
        end

        def string=(value)
          @backing_store.set("string", value)
        end

        # Instantiates a new SesCompatibleConfigAccessKeyIdLast4 and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a ses_compatible_config_access_key_id_last4
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = SesCompatibleConfigAccessKeyIdLast4.new
          val_string = parse_node.get_string_value
          if !val_string.nil?
            result.string = val_string
          else
            result.ses_compatible_config_access_key_id_last4_member1 = Sphericon::Generated::Models::SesCompatibleConfigAccessKeyIdLast4Member1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("SesCompatibleConfig_accessKeyIdLast4Member1")) if @backing_store.get("SesCompatibleConfig_accessKeyIdLast4Member1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("string").nil?
            writer.write_string_value(nil, @backing_store.get("string"))
          else
            composed_values = [@backing_store.get("SesCompatibleConfig_accessKeyIdLast4Member1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
