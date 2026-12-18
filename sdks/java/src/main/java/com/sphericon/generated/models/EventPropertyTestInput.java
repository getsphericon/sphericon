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
 * Composed type wrapper for classes {@link BooleanPropertyTestInput}, {@link ListTestInput}, {@link NumberTestInput}, {@link PresenceTestInput}, {@link TextTestInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventPropertyTestInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventPropertyTestInput} and sets the default values.
     */
    public EventPropertyTestInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventPropertyTestInput}
     */
    @jakarta.annotation.Nonnull
    public static EventPropertyTestInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EventPropertyTestInput result = new EventPropertyTestInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("boolean".equalsIgnoreCase(mappingValue)) {
                result.setBooleanPropertyTestInput(new BooleanPropertyTestInput());
            } else if ("list".equalsIgnoreCase(mappingValue)) {
                result.setListTestInput(new ListTestInput());
            } else if ("number".equalsIgnoreCase(mappingValue)) {
                result.setNumberTestInput(new NumberTestInput());
            } else if ("presence".equalsIgnoreCase(mappingValue)) {
                result.setPresenceTestInput(new PresenceTestInput());
            } else if ("text".equalsIgnoreCase(mappingValue)) {
                result.setTextTestInput(new TextTestInput());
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
     * Gets the BooleanPropertyTestInput property value. Composed type representation for type {@link BooleanPropertyTestInput}
     * @return a {@link BooleanPropertyTestInput}
     */
    @jakarta.annotation.Nullable
    public BooleanPropertyTestInput getBooleanPropertyTestInput() {
        return this.backingStore.get("booleanPropertyTestInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getBooleanPropertyTestInput() != null) {
            return this.getBooleanPropertyTestInput().getFieldDeserializers();
        } else if (this.getListTestInput() != null) {
            return this.getListTestInput().getFieldDeserializers();
        } else if (this.getNumberTestInput() != null) {
            return this.getNumberTestInput().getFieldDeserializers();
        } else if (this.getPresenceTestInput() != null) {
            return this.getPresenceTestInput().getFieldDeserializers();
        } else if (this.getTextTestInput() != null) {
            return this.getTextTestInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the ListTestInput property value. Composed type representation for type {@link ListTestInput}
     * @return a {@link ListTestInput}
     */
    @jakarta.annotation.Nullable
    public ListTestInput getListTestInput() {
        return this.backingStore.get("listTestInput");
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
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getBooleanPropertyTestInput() != null) {
            writer.writeObjectValue(null, this.getBooleanPropertyTestInput());
        } else if (this.getListTestInput() != null) {
            writer.writeObjectValue(null, this.getListTestInput());
        } else if (this.getNumberTestInput() != null) {
            writer.writeObjectValue(null, this.getNumberTestInput());
        } else if (this.getPresenceTestInput() != null) {
            writer.writeObjectValue(null, this.getPresenceTestInput());
        } else if (this.getTextTestInput() != null) {
            writer.writeObjectValue(null, this.getTextTestInput());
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
     * Sets the BooleanPropertyTestInput property value. Composed type representation for type {@link BooleanPropertyTestInput}
     * @param value Value to set for the BooleanPropertyTestInput property.
     */
    public void setBooleanPropertyTestInput(@jakarta.annotation.Nullable final BooleanPropertyTestInput value) {
        this.backingStore.set("booleanPropertyTestInput", value);
    }
    /**
     * Sets the ListTestInput property value. Composed type representation for type {@link ListTestInput}
     * @param value Value to set for the ListTestInput property.
     */
    public void setListTestInput(@jakarta.annotation.Nullable final ListTestInput value) {
        this.backingStore.set("listTestInput", value);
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
}
