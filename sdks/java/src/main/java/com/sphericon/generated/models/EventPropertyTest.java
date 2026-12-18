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
 * Composed type wrapper for classes {@link BooleanPropertyTest}, {@link ListTest}, {@link NumberTest}, {@link PresenceTest}, {@link TextTest}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventPropertyTest implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventPropertyTest} and sets the default values.
     */
    public EventPropertyTest() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventPropertyTest}
     */
    @jakarta.annotation.Nonnull
    public static EventPropertyTest createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final EventPropertyTest result = new EventPropertyTest();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("boolean".equalsIgnoreCase(mappingValue)) {
                result.setBooleanPropertyTest(new BooleanPropertyTest());
            } else if ("list".equalsIgnoreCase(mappingValue)) {
                result.setListTest(new ListTest());
            } else if ("number".equalsIgnoreCase(mappingValue)) {
                result.setNumberTest(new NumberTest());
            } else if ("presence".equalsIgnoreCase(mappingValue)) {
                result.setPresenceTest(new PresenceTest());
            } else if ("text".equalsIgnoreCase(mappingValue)) {
                result.setTextTest(new TextTest());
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
     * Gets the BooleanPropertyTest property value. Composed type representation for type {@link BooleanPropertyTest}
     * @return a {@link BooleanPropertyTest}
     */
    @jakarta.annotation.Nullable
    public BooleanPropertyTest getBooleanPropertyTest() {
        return this.backingStore.get("booleanPropertyTest");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getBooleanPropertyTest() != null) {
            return this.getBooleanPropertyTest().getFieldDeserializers();
        } else if (this.getListTest() != null) {
            return this.getListTest().getFieldDeserializers();
        } else if (this.getNumberTest() != null) {
            return this.getNumberTest().getFieldDeserializers();
        } else if (this.getPresenceTest() != null) {
            return this.getPresenceTest().getFieldDeserializers();
        } else if (this.getTextTest() != null) {
            return this.getTextTest().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the ListTest property value. Composed type representation for type {@link ListTest}
     * @return a {@link ListTest}
     */
    @jakarta.annotation.Nullable
    public ListTest getListTest() {
        return this.backingStore.get("listTest");
    }
    /**
     * Gets the NumberTest property value. Composed type representation for type {@link NumberTest}
     * @return a {@link NumberTest}
     */
    @jakarta.annotation.Nullable
    public NumberTest getNumberTest() {
        return this.backingStore.get("numberTest");
    }
    /**
     * Gets the PresenceTest property value. Composed type representation for type {@link PresenceTest}
     * @return a {@link PresenceTest}
     */
    @jakarta.annotation.Nullable
    public PresenceTest getPresenceTest() {
        return this.backingStore.get("presenceTest");
    }
    /**
     * Gets the TextTest property value. Composed type representation for type {@link TextTest}
     * @return a {@link TextTest}
     */
    @jakarta.annotation.Nullable
    public TextTest getTextTest() {
        return this.backingStore.get("textTest");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getBooleanPropertyTest() != null) {
            writer.writeObjectValue(null, this.getBooleanPropertyTest());
        } else if (this.getListTest() != null) {
            writer.writeObjectValue(null, this.getListTest());
        } else if (this.getNumberTest() != null) {
            writer.writeObjectValue(null, this.getNumberTest());
        } else if (this.getPresenceTest() != null) {
            writer.writeObjectValue(null, this.getPresenceTest());
        } else if (this.getTextTest() != null) {
            writer.writeObjectValue(null, this.getTextTest());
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
     * Sets the BooleanPropertyTest property value. Composed type representation for type {@link BooleanPropertyTest}
     * @param value Value to set for the BooleanPropertyTest property.
     */
    public void setBooleanPropertyTest(@jakarta.annotation.Nullable final BooleanPropertyTest value) {
        this.backingStore.set("booleanPropertyTest", value);
    }
    /**
     * Sets the ListTest property value. Composed type representation for type {@link ListTest}
     * @param value Value to set for the ListTest property.
     */
    public void setListTest(@jakarta.annotation.Nullable final ListTest value) {
        this.backingStore.set("listTest", value);
    }
    /**
     * Sets the NumberTest property value. Composed type representation for type {@link NumberTest}
     * @param value Value to set for the NumberTest property.
     */
    public void setNumberTest(@jakarta.annotation.Nullable final NumberTest value) {
        this.backingStore.set("numberTest", value);
    }
    /**
     * Sets the PresenceTest property value. Composed type representation for type {@link PresenceTest}
     * @param value Value to set for the PresenceTest property.
     */
    public void setPresenceTest(@jakarta.annotation.Nullable final PresenceTest value) {
        this.backingStore.set("presenceTest", value);
    }
    /**
     * Sets the TextTest property value. Composed type representation for type {@link TextTest}
     * @param value Value to set for the TextTest property.
     */
    public void setTextTest(@jakarta.annotation.Nullable final TextTest value) {
        this.backingStore.set("textTest", value);
    }
}
