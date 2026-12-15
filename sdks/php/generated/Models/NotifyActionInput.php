<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * An Action that notifies Members, as a request writes it
*/
class NotifyActionInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new NotifyActionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return NotifyActionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): NotifyActionInput {
        return new NotifyActionInput();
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
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(NotifyActionInput_type::class)),
        ];
    }

    /**
     * Gets the membershipIds property value. The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. AMembership that is not the Workspace's is refused, so a draft naming a Member who left mustdrop them before it is saved again.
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
     * Gets the text property value. The author's text, Liquid in plain text, at most 1,000 characters: it names the Contact'sfields and `event` (`event.action`, `event.properties.<key>`). A text that does not parse isrefused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and nevera link.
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
     * @return NotifyActionInput_type|null
    */
    public function getType(): ?NotifyActionInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof NotifyActionInput_type) {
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
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the membershipIds property value. The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. AMembership that is not the Workspace's is refused, so a draft naming a Member who left mustdrop them before it is saved again.
     * @param array<string>|null $value Value to set for the membershipIds property.
    */
    public function setMembershipIds(?array $value): void {
        $this->getBackingStore()->set('membershipIds', $value);
    }

    /**
     * Sets the text property value. The author's text, Liquid in plain text, at most 1,000 characters: it names the Contact'sfields and `event` (`event.action`, `event.properties.<key>`). A text that does not parse isrefused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and nevera link.
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param NotifyActionInput_type|null $value Value to set for the type property.
    */
    public function setType(?NotifyActionInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
