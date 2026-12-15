<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * An Action that mails chosen Members of the Workspace a Notice about the Contact, from theSystem sender, in a fixed frame that names the Rule, the Contact and links to the Contact. Therecipients are Memberships, never addresses: a Member who left the Workspace stops getting it.Over the Workspace's hourly cap, with no Member left, with no System sender or with a text thatcannot be rendered with the Contact's data, the Action is skipped, with `notify_cap`,`no_members`, `no_system_sender` or `render_failed`.
*/
class NotifyAction implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new NotifyAction and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return NotifyAction
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): NotifyAction {
        return new NotifyAction();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'membershipIds' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setMembershipIds($val);
            },
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(NotifyAction_type::class)),
        ];
    }

    /**
     * Gets the membershipIds property value. The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
     * @return array<string>|null
    */
    public function getMembershipIds(): ?array {
        $val = $this->getBackingStore()->get('membershipIds');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'membershipIds'");
    }

    /**
     * Gets the text property value. The author's text, Liquid in plain text that names the Contact's fields and `event`
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Gets the type property value. The type property
     * @return NotifyAction_type|null
    */
    public function getType(): ?NotifyAction_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof NotifyAction_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfPrimitiveValues('membershipIds', $this->getMembershipIds());
        $writer->writeStringValue('text', $this->getText());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the membershipIds property value. The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
     * @param array<string>|null $value Value to set for the membershipIds property.
    */
    public function setMembershipIds(?array $value): void {
        $this->getBackingStore()->set('membershipIds', $value);
    }

    /**
     * Sets the text property value. The author's text, Liquid in plain text that names the Contact's fields and `event`
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param NotifyAction_type|null $value Value to set for the type property.
    */
    public function setType(?NotifyAction_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
