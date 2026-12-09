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
 * Composed type wrapper for classes {@link MomentTest}, {@link NumberTest}, {@link PresenceTest}, {@link TextTest}, {@link WithinLastTest}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CustomFieldTest implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CustomFieldTest} and sets the default values.
     */
    public CustomFieldTest() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CustomFieldTest}
     */
    @jakarta.annotation.Nonnull
    public static CustomFieldTest createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final CustomFieldTest result = new CustomFieldTest();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("moment".equalsIgnoreCase(mappingValue)) {
                result.setMomentTest(new MomentTest());
            } else if ("number".equalsIgnoreCase(mappingValue)) {
                result.setNumberTest(new NumberTest());
            } else if ("presence".equalsIgnoreCase(mappingValue)) {
                result.setPresenceTest(new PresenceTest());
            } else if ("text".equalsIgnoreCase(mappingValue)) {
                result.setTextTest(new TextTest());
            } else if ("withinLast".equalsIgnoreCase(mappingValue)) {
                result.setWithinLastTest(new WithinLastTest());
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
        if (this.getMomentTest() != null) {
            return this.getMomentTest().getFieldDeserializers();
        } else if (this.getNumberTest() != null) {
            return this.getNumberTest().getFieldDeserializers();
        } else if (this.getPresenceTest() != null) {
            return this.getPresenceTest().getFieldDeserializers();
        } else if (this.getTextTest() != null) {
            return this.getTextTest().getFieldDeserializers();
        } else if (this.getWithinLastTest() != null) {
            return this.getWithinLastTest().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the MomentTest property value. Composed type representation for type {@link MomentTest}
     * @return a {@link MomentTest}
     */
    @jakarta.annotation.Nullable
    public MomentTest getMomentTest() {
        return this.backingStore.get("momentTest");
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
     * Gets the WithinLastTest property value. Composed type representation for type {@link WithinLastTest}
     * @return a {@link WithinLastTest}
     */
    @jakarta.annotation.Nullable
    public WithinLastTest getWithinLastTest() {
        return this.backingStore.get("withinLastTest");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getMomentTest() != null) {
            writer.writeObjectValue(null, this.getMomentTest());
        } else if (this.getNumberTest() != null) {
            writer.writeObjectValue(null, this.getNumberTest());
        } else if (this.getPresenceTest() != null) {
            writer.writeObjectValue(null, this.getPresenceTest());
        } else if (this.getTextTest() != null) {
            writer.writeObjectValue(null, this.getTextTest());
        } else if (this.getWithinLastTest() != null) {
            writer.writeObjectValue(null, this.getWithinLastTest());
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
     * Sets the MomentTest property value. Composed type representation for type {@link MomentTest}
     * @param value Value to set for the MomentTest property.
     */
    public void setMomentTest(@jakarta.annotation.Nullable final MomentTest value) {
        this.backingStore.set("momentTest", value);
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
    /**
     * Sets the WithinLastTest property value. Composed type representation for type {@link WithinLastTest}
     * @param value Value to set for the WithinLastTest property.
     */
    public void setWithinLastTest(@jakarta.annotation.Nullable final WithinLastTest value) {
        this.backingStore.set("withinLastTest", value);
    }
}
