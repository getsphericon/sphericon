package com.sphericon.generated.models;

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
 * An Action that notifies Members, as a request writes it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class NotifyActionInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link NotifyActionInput} and sets the default values.
     */
    public NotifyActionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link NotifyActionInput}
     */
    @jakarta.annotation.Nonnull
    public static NotifyActionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new NotifyActionInput();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("membershipIds", (n) -> { this.setMembershipIds(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("text", (n) -> { this.setText(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(NotifyActionInputType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the membershipIds property value. The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. AMembership that is not the Workspace&apos;s is refused, so a draft naming a Member who left mustdrop them before it is saved again.
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getMembershipIds() {
        return this.backingStore.get("membershipIds");
    }
    /**
     * Gets the text property value. The author&apos;s text, Liquid in plain text, at most 1,000 characters: it names the Contact&apos;sfields and `event` (`event.action`, `event.properties.&lt;key&gt;`). A text that does not parse isrefused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and nevera link.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getText() {
        return this.backingStore.get("text");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link NotifyActionInputType}
     */
    @jakarta.annotation.Nullable
    public NotifyActionInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfPrimitiveValues("membershipIds", this.getMembershipIds());
        writer.writeStringValue("text", this.getText());
        writer.writeEnumValue("type", this.getType());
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
     * Sets the membershipIds property value. The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. AMembership that is not the Workspace&apos;s is refused, so a draft naming a Member who left mustdrop them before it is saved again.
     * @param value Value to set for the membershipIds property.
     */
    public void setMembershipIds(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("membershipIds", value);
    }
    /**
     * Sets the text property value. The author&apos;s text, Liquid in plain text, at most 1,000 characters: it names the Contact&apos;sfields and `event` (`event.action`, `event.properties.&lt;key&gt;`). A text that does not parse isrefused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and nevera link.
     * @param value Value to set for the text property.
     */
    public void setText(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("text", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final NotifyActionInputType value) {
        this.backingStore.set("type", value);
    }
}
