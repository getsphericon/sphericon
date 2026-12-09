package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Composed type wrapper for classes {@link MomentTestInput}, {@link NumberTestInput}, {@link PresenceTestInput}, {@link TextTestInput}, {@link WithinLastTestInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CustomFieldTestInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CustomFieldTestInput} and sets the default values.
     */
    public CustomFieldTestInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CustomFieldTestInput}
     */
    @jakarta.annotation.Nonnull
    public static CustomFieldTestInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final CustomFieldTestInput result = new CustomFieldTestInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("moment".equalsIgnoreCase(mappingValue)) {
                result.setMomentTestInput(new MomentTestInput());
            } else if ("number".equalsIgnoreCase(mappingValue)) {
                result.setNumberTestInput(new NumberTestInput());
            } else if ("presence".equalsIgnoreCase(mappingValue)) {
                result.setPresenceTestInput(new PresenceTestInput());
            } else if ("text".equalsIgnoreCase(mappingValue)) {
                result.setTextTestInput(new TextTestInput());
            } else if ("withinLast".equalsIgnoreCase(mappingValue)) {
                result.setWithinLastTestInput(new WithinLastTestInput());
            }
        }
        return result;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getMomentTestInput() != null) {
            return this.getMomentTestInput().getFieldDeserializers();
        } else if (this.getNumberTestInput() != null) {
            return this.getNumberTestInput().getFieldDeserializers();
        } else if (this.getPresenceTestInput() != null) {
            return this.getPresenceTestInput().getFieldDeserializers();
        } else if (this.getTextTestInput() != null) {
            return this.getTextTestInput().getFieldDeserializers();
        } else if (this.getWithinLastTestInput() != null) {
            return this.getWithinLastTestInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the MomentTestInput property value. Composed type representation for type {@link MomentTestInput}
     * @return a {@link MomentTestInput}
     */
    @jakarta.annotation.Nullable
    public MomentTestInput getMomentTestInput() {
        return this.backingStore.get("momentTestInput");
    }
    /**
     * Gets the NumberTestInput property value. Composed type representation for type {@link NumberTestInput}
     * @return a {@link NumberTestInput}
     */
    @jakarta.annotation.Nullable
    public NumberTestInput getNumberTestInput() {
        return this.backingStore.get("numberTestInput");
    }
    /**
     * Gets the PresenceTestInput property value. Composed type representation for type {@link PresenceTestInput}
     * @return a {@link PresenceTestInput}
     */
    @jakarta.annotation.Nullable
    public PresenceTestInput getPresenceTestInput() {
        return this.backingStore.get("presenceTestInput");
    }
    /**
     * Gets the TextTestInput property value. Composed type representation for type {@link TextTestInput}
     * @return a {@link TextTestInput}
     */
    @jakarta.annotation.Nullable
    public TextTestInput getTextTestInput() {
        return this.backingStore.get("textTestInput");
    }
    /**
     * Gets the WithinLastTestInput property value. Composed type representation for type {@link WithinLastTestInput}
     * @return a {@link WithinLastTestInput}
     */
    @jakarta.annotation.Nullable
    public WithinLastTestInput getWithinLastTestInput() {
        return this.backingStore.get("withinLastTestInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getMomentTestInput() != null) {
            writer.writeObjectValue(null, this.getMomentTestInput());
        } else if (this.getNumberTestInput() != null) {
            writer.writeObjectValue(null, this.getNumberTestInput());
        } else if (this.getPresenceTestInput() != null) {
            writer.writeObjectValue(null, this.getPresenceTestInput());
        } else if (this.getTextTestInput() != null) {
            writer.writeObjectValue(null, this.getTextTestInput());
        } else if (this.getWithinLastTestInput() != null) {
            writer.writeObjectValue(null, this.getWithinLastTestInput());
        }
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the MomentTestInput property value. Composed type representation for type {@link MomentTestInput}
     * @param value Value to set for the MomentTestInput property.
     */
    public void setMomentTestInput(@jakarta.annotation.Nullable final MomentTestInput value) {
        this.backingStore.set("momentTestInput", value);
    }
    /**
     * Sets the NumberTestInput property value. Composed type representation for type {@link NumberTestInput}
     * @param value Value to set for the NumberTestInput property.
     */
    public void setNumberTestInput(@jakarta.annotation.Nullable final NumberTestInput value) {
        this.backingStore.set("numberTestInput", value);
    }
    /**
     * Sets the PresenceTestInput property value. Composed type representation for type {@link PresenceTestInput}
     * @param value Value to set for the PresenceTestInput property.
     */
    public void setPresenceTestInput(@jakarta.annotation.Nullable final PresenceTestInput value) {
        this.backingStore.set("presenceTestInput", value);
    }
    /**
     * Sets the TextTestInput property value. Composed type representation for type {@link TextTestInput}
     * @param value Value to set for the TextTestInput property.
     */
    public void setTextTestInput(@jakarta.annotation.Nullable final TextTestInput value) {
        this.backingStore.set("textTestInput", value);
    }
    /**
     * Sets the WithinLastTestInput property value. Composed type representation for type {@link WithinLastTestInput}
     * @param value Value to set for the WithinLastTestInput property.
     */
    public void setWithinLastTestInput(@jakarta.annotation.Nullable final WithinLastTestInput value) {
        this.backingStore.set("withinLastTestInput", value);
    }
}
